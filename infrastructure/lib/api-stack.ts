import * as cdk from 'aws-cdk-lib';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import * as apigateway from 'aws-cdk-lib/aws-apigateway';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as logs from 'aws-cdk-lib/aws-logs';
import * as iam from 'aws-cdk-lib/aws-iam';
import { Construct } from 'constructs';
import * as path from 'path';

interface ApiStackProps extends cdk.StackProps {
  eventStoreTable: dynamodb.ITable;
  accountsTable: dynamodb.ITable;
  environment: 'staging' | 'production';
  onboardingStateMachineArn: string;
  verifyLambda: lambda.IFunction;
}

/**
 * ApiStack creates the REST API for the event-sourced financial system.
 *
 * Endpoints:
 * - POST /accounts - Create a new account
 * - GET /accounts/{id} - Get account details (strongly consistent)
 * - GET /accounts/{id}/balance - Get account balance (eventually consistent, fast)
 * - POST /accounts/{id}/deposit - Deposit funds
 * - POST /accounts/{id}/withdraw - Withdraw funds
 * - POST /transfers - Initiate a transfer between accounts
 * - GET /transfers/{id} - Get transfer status
 */
export class ApiStack extends cdk.Stack {
  public readonly apiUrl: string;

  constructor(scope: Construct, id: string, props: ApiStackProps) {
    super(scope, id, props);

    const { environment } = props;

    // Log group for Lambda
    const logGroup = new logs.LogGroup(this, 'AccountApiLogGroup', {
      logGroupName: `/aws/lambda/EventSourcingFinance-${environment}-AccountApi`,
      retention: logs.RetentionDays.ONE_WEEK,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    // Lambda function for API
    const apiHandler = new lambda.Function(this, 'AccountApiHandler', {
      functionName: `EventSourcingFinance-${environment}-AccountApi`,
      runtime: lambda.Runtime.PROVIDED_AL2023,
      handler: 'bootstrap',
      code: lambda.Code.fromAsset(path.join(__dirname, '../../dist/lambda/api')),
      architecture: lambda.Architecture.ARM_64,
      memorySize: 256,
      timeout: cdk.Duration.seconds(30),
      environment: {
        EVENT_STORE_TABLE: props.eventStoreTable.tableName,
        ACCOUNTS_TABLE: props.accountsTable.tableName,
        ONBOARDING_STATE_MACHINE_ARN: props.onboardingStateMachineArn,
      },
      logGroup: logGroup,
    });

    // Grant Lambda permissions to read/write event store
    props.eventStoreTable.grantReadWriteData(apiHandler);

    // Grant Lambda permissions to read accounts projection
    props.accountsTable.grantReadData(apiHandler);

    // Grant Lambda permission to start the onboarding Step Functions execution
    apiHandler.addToRolePolicy(new iam.PolicyStatement({
      actions: ['states:StartExecution'],
      resources: [props.onboardingStateMachineArn],
    }));

    // API Gateway REST API
    const api = new apigateway.RestApi(this, 'AccountApi', {
      restApiName: 'EventSourcingFinance API',
      description: 'REST API for event-sourced financial accounts',
      deployOptions: {
        stageName: 'v1',
        throttlingRateLimit: 100,
        throttlingBurstLimit: 200,
      },
      defaultCorsPreflightOptions: {
        allowOrigins: apigateway.Cors.ALL_ORIGINS,
        allowMethods: apigateway.Cors.ALL_METHODS,
        allowHeaders: ['Content-Type', 'Authorization'],
      },
    });

    // Lambda integration (proxy mode)
    const lambdaIntegration = new apigateway.LambdaIntegration(apiHandler, {
      proxy: true,
    });

    // Routes
    // POST /accounts
    const accounts = api.root.addResource('accounts');
    accounts.addMethod('POST', lambdaIntegration);

    // /accounts/{id}
    const accountById = accounts.addResource('{id}');
    // GET /accounts/{id}
    accountById.addMethod('GET', lambdaIntegration);

    // POST /accounts/{id}/deposit
    const deposit = accountById.addResource('deposit');
    deposit.addMethod('POST', lambdaIntegration);

    // POST /accounts/{id}/withdraw
    const withdraw = accountById.addResource('withdraw');
    withdraw.addMethod('POST', lambdaIntegration);

    // GET /accounts/{id}/balance - Fast eventually consistent read
    const balance = accountById.addResource('balance');
    balance.addMethod('GET', lambdaIntegration);

    // POST /onboarding - Start user onboarding workflow
    const onboarding = api.root.addResource('onboarding');
    onboarding.addMethod('POST', lambdaIntegration);

    // GET /verify - Email verification link handler (verify Lambda)
    const verifyIntegration = new apigateway.LambdaIntegration(props.verifyLambda, { proxy: true });
    const verify = api.root.addResource('verify');
    verify.addMethod('GET', verifyIntegration);

    // Transfer routes
    // POST /transfers
    const transfers = api.root.addResource('transfers');
    transfers.addMethod('POST', lambdaIntegration);

    // GET /transfers/{id}
    const transferById = transfers.addResource('{id}');
    transferById.addMethod('GET', lambdaIntegration);

    // Store API URL
    this.apiUrl = api.url;

    // Outputs
    new cdk.CfnOutput(this, 'ApiEndpoint', {
      value: api.url,
      description: 'API Gateway endpoint URL',
      exportName: `${environment}-AccountApiEndpoint`,
    });

    new cdk.CfnOutput(this, 'LambdaFunctionArn', {
      value: apiHandler.functionArn,
      description: 'Lambda function ARN',
      exportName: `${environment}-AccountApiLambdaArn`,
    });
  }
}
