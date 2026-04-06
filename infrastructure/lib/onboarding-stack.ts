import * as cdk from 'aws-cdk-lib';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import * as sfn from 'aws-cdk-lib/aws-stepfunctions';
import * as tasks from 'aws-cdk-lib/aws-stepfunctions-tasks';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as logs from 'aws-cdk-lib/aws-logs';
import * as iam from 'aws-cdk-lib/aws-iam';
import { Construct } from 'constructs';
import * as path from 'path';

interface OnboardingStackProps extends cdk.StackProps {
  eventStoreTable: dynamodb.ITable;
  environment: 'staging' | 'production';
  fromEmail: string;
  verifyBaseUrl: string;
}

/**
 * OnboardingStack creates the user onboarding flow using AWS Step Functions.
 *
 * State machine:
 *  1. RegisterUser          - creates User aggregate
 *  2. SendVerificationEmail - sends SES email with taskToken embedded in link
 *  3. WaitForVerification   - pauses up to 7 days (waitForTaskToken)
 *     ├─ success → VerifyEmail → ActivateUser
 *     └─ timeout → ExpireUser
 */
export class OnboardingStack extends cdk.Stack {
  public readonly stateMachineArn: string;
  public readonly verifyLambda: lambda.Function;

  constructor(scope: Construct, id: string, props: OnboardingStackProps) {
    super(scope, id, props);

    const { environment, eventStoreTable, fromEmail, verifyBaseUrl } = props;

    // --- Onboarding Lambda (handles all Step Functions tasks) ---

    const onboardingLogGroup = new logs.LogGroup(this, 'OnboardingLogGroup', {
      logGroupName: `/aws/lambda/EventSourcingFinance-${environment}-Onboarding`,
      retention: logs.RetentionDays.ONE_WEEK,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    const onboardingLambda = new lambda.Function(this, 'OnboardingHandler', {
      functionName: `EventSourcingFinance-${environment}-Onboarding`,
      runtime: lambda.Runtime.PROVIDED_AL2023,
      handler: 'bootstrap',
      code: lambda.Code.fromAsset(path.join(__dirname, '../../dist/lambda/onboarding')),
      architecture: lambda.Architecture.ARM_64,
      memorySize: 256,
      timeout: cdk.Duration.seconds(30),
      environment: {
        EVENT_STORE_TABLE: eventStoreTable.tableName,
        EMAIL_PROVIDER: 'ses',
        FROM_EMAIL: fromEmail,
        VERIFY_BASE_URL: verifyBaseUrl,
      },
      logGroup: onboardingLogGroup,
    });

    eventStoreTable.grantReadWriteData(onboardingLambda);

    // --- Verify Lambda (email link handler) ---

    const verifyLogGroup = new logs.LogGroup(this, 'VerifyLogGroup', {
      logGroupName: `/aws/lambda/EventSourcingFinance-${environment}-Verify`,
      retention: logs.RetentionDays.ONE_WEEK,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    const verifyLambda = new lambda.Function(this, 'VerifyHandler', {
      functionName: `EventSourcingFinance-${environment}-Verify`,
      runtime: lambda.Runtime.PROVIDED_AL2023,
      handler: 'bootstrap',
      code: lambda.Code.fromAsset(path.join(__dirname, '../../dist/lambda/verify')),
      architecture: lambda.Architecture.ARM_64,
      memorySize: 256,
      timeout: cdk.Duration.seconds(30),
      environment: {
        EVENT_STORE_TABLE: eventStoreTable.tableName,
      },
      logGroup: verifyLogGroup,
    });

    eventStoreTable.grantReadWriteData(verifyLambda);

    // --- Step Functions State Machine ---

    // Step 1: Register user
    const registerTask = new tasks.LambdaInvoke(this, 'RegisterUser', {
      lambdaFunction: onboardingLambda,
      payload: sfn.TaskInput.fromObject({
        task: 'register',
        user_id: sfn.JsonPath.stringAt('$.user_id'),
        email: sfn.JsonPath.stringAt('$.email'),
        name: sfn.JsonPath.stringAt('$.name'),
      }),
      resultSelector: { 'user_id.$': '$.Payload.user_id' },
      resultPath: '$',
    });

    // Step 2: Send verification email (waitForTaskToken — pauses here)
    const sendEmailTask = new tasks.LambdaInvoke(this, 'SendVerificationEmail', {
      lambdaFunction: onboardingLambda,
      integrationPattern: sfn.IntegrationPattern.WAIT_FOR_TASK_TOKEN,
      payload: sfn.TaskInput.fromObject({
        task: 'send_email',
        user_id: sfn.JsonPath.stringAt('$.user_id'),
        task_token: sfn.JsonPath.taskToken,  // injected by Step Functions
      }),
      // Heartbeat = 7 days — if the user doesn't click within 7 days, timeout fires
      heartbeat: cdk.Duration.days(7),
      resultSelector: { 'user_id.$': '$.user_id' },
      resultPath: '$',
    });

    // Step 4 (success path): Verify email
    const verifyTask = new tasks.LambdaInvoke(this, 'VerifyEmail', {
      lambdaFunction: onboardingLambda,
      payload: sfn.TaskInput.fromObject({
        task: 'verify',
        user_id: sfn.JsonPath.stringAt('$.user_id'),
      }),
      resultSelector: { 'user_id.$': '$.Payload.user_id' },
      resultPath: '$',
    });

    // Step 5 (timeout path): Expire user
    const expireTask = new tasks.LambdaInvoke(this, 'ExpireUser', {
      lambdaFunction: onboardingLambda,
      payload: sfn.TaskInput.fromObject({
        task: 'expire',
        user_id: sfn.JsonPath.stringAt('$.user_id'),
      }),
      resultPath: sfn.JsonPath.DISCARD,
    });

    // Step 6: Activate user + create account
    const activateTask = new tasks.LambdaInvoke(this, 'ActivateUser', {
      lambdaFunction: onboardingLambda,
      payload: sfn.TaskInput.fromObject({
        task: 'activate',
        user_id: sfn.JsonPath.stringAt('$.user_id'),
      }),
      resultSelector: {
        'user_id.$': '$.Payload.user_id',
        'account_id.$': '$.Payload.account_id',
      },
      resultPath: '$',
    });

    // Wire timeout catch on the WaitForVerification (sendEmail) task
    sendEmailTask.addCatch(expireTask, {
      errors: ['States.HeartbeatTimeout'],
      resultPath: sfn.JsonPath.DISCARD,
    });

    // Chain: register → sendEmail → verify → activate
    const definition = registerTask
      .next(sendEmailTask)
      .next(verifyTask)
      .next(activateTask);

    const stateMachineLogGroup = new logs.LogGroup(this, 'StateMachineLogGroup', {
      logGroupName: `/aws/states/EventSourcingFinance-${environment}-Onboarding`,
      retention: logs.RetentionDays.ONE_MONTH,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    const stateMachine = new sfn.StateMachine(this, 'OnboardingStateMachine', {
      stateMachineName: `EventSourcingFinance-${environment}-Onboarding`,
      definitionBody: sfn.DefinitionBody.fromChainable(definition),
      stateMachineType: sfn.StateMachineType.STANDARD,
      timeout: cdk.Duration.days(8), // slightly longer than the 7-day heartbeat
      logs: {
        destination: stateMachineLogGroup,
        level: sfn.LogLevel.ALL,
      },
    });

    // Allow verify Lambda to resume the state machine
    verifyLambda.addToRolePolicy(new iam.PolicyStatement({
      actions: ['states:SendTaskSuccess', 'states:SendTaskFailure'],
      resources: [stateMachine.stateMachineArn],
    }));

    this.stateMachineArn = stateMachine.stateMachineArn;
    this.verifyLambda = verifyLambda;

    // Outputs
    new cdk.CfnOutput(this, 'StateMachineArn', {
      value: stateMachine.stateMachineArn,
      exportName: `${environment}-OnboardingStateMachineArn`,
    });

    new cdk.CfnOutput(this, 'VerifyLambdaArn', {
      value: verifyLambda.functionArn,
      exportName: `${environment}-VerifyLambdaArn`,
    });
  }
}