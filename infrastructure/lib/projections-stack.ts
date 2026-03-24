import * as cdk from 'aws-cdk-lib';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import * as lambdaEventSources from 'aws-cdk-lib/aws-lambda-event-sources';
import * as logs from 'aws-cdk-lib/aws-logs';
import { Construct } from 'constructs';
import * as path from 'path';

interface ProjectionsStackProps extends cdk.StackProps {
  eventStoreTable: dynamodb.ITable;
  environment: 'staging' | 'production';
}

/**
 * ProjectionsStack creates the CQRS read model infrastructure.
 *
 * Components:
 * - Accounts table: Denormalized read model for fast account queries
 * - Projector Lambda: Processes DynamoDB Streams to maintain projections
 */
export class ProjectionsStack extends cdk.Stack {
  public readonly accountsTable: dynamodb.Table;

  constructor(scope: Construct, id: string, props: ProjectionsStackProps) {
    super(scope, id, props);

    const { environment } = props;

    // Accounts table (read model)
    this.accountsTable = new dynamodb.Table(this, 'Accounts', {
      tableName: `${environment}-Accounts`,
      partitionKey: {
        name: 'PK',
        type: dynamodb.AttributeType.STRING,
      },
      sortKey: {
        name: 'SK',
        type: dynamodb.AttributeType.STRING,
      },
      billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
      removalPolicy: cdk.RemovalPolicy.RETAIN,
    });

    // Log group for Projector Lambda
    const logGroup = new logs.LogGroup(this, 'ProjectorLogGroup', {
      logGroupName: `/aws/lambda/EventSourcingFinance-${environment}-Projector`,
      retention: logs.RetentionDays.ONE_WEEK,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    // Projector Lambda
    const projectorHandler = new lambda.Function(this, 'ProjectorHandler', {
      functionName: `EventSourcingFinance-${environment}-Projector`,
      runtime: lambda.Runtime.PROVIDED_AL2023,
      handler: 'bootstrap',
      code: lambda.Code.fromAsset(path.join(__dirname, '../../dist/lambda/projector')),
      architecture: lambda.Architecture.ARM_64,
      memorySize: 256,
      timeout: cdk.Duration.seconds(30),
      environment: {
        ACCOUNTS_TABLE: this.accountsTable.tableName,
      },
      logGroup: logGroup,
    });

    // Grant permissions
    this.accountsTable.grantReadWriteData(projectorHandler);

    // Connect to DynamoDB Streams
    projectorHandler.addEventSource(
      new lambdaEventSources.DynamoEventSource(props.eventStoreTable, {
        startingPosition: lambda.StartingPosition.TRIM_HORIZON,
        batchSize: 100,
        maxBatchingWindow: cdk.Duration.seconds(5),
        retryAttempts: 3,
        bisectBatchOnError: true,
        reportBatchItemFailures: true,
      })
    );

    // Outputs
    new cdk.CfnOutput(this, 'AccountsTableName', {
      value: this.accountsTable.tableName,
      description: 'Name of the Accounts read model table',
      exportName: `${environment}-AccountsTableName`,
    });

    new cdk.CfnOutput(this, 'AccountsTableArn', {
      value: this.accountsTable.tableArn,
      description: 'ARN of the Accounts read model table',
      exportName: `${environment}-AccountsTableArn`,
    });

    new cdk.CfnOutput(this, 'ProjectorFunctionArn', {
      value: projectorHandler.functionArn,
      description: 'ARN of the Projector Lambda function',
      exportName: `${environment}-ProjectorFunctionArn`,
    });
  }
}
