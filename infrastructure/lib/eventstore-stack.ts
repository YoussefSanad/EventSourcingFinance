import * as cdk from 'aws-cdk-lib';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import { Construct } from 'constructs';

/**
 * EventStoreStack creates the DynamoDB table for event sourcing.
 *
 * Table Design:
 * - PK (Partition Key): "AggregateType#AggregateID" - Groups all events for one aggregate
 * - SK (Sort Key): "v#000001" - Version number, zero-padded for correct sorting
 *
 * This design enables:
 * - Single query to load all events for an aggregate
 * - Conditional writes for optimistic concurrency (version conflict detection)
 * - Efficient range queries for loading events from a specific version
 */
interface EventStoreStackProps extends cdk.StackProps {
  environment: 'staging' | 'production';
}

export class EventStoreStack extends cdk.Stack {
  public readonly eventStoreTable: dynamodb.Table;

  constructor(scope: Construct, id: string, props: EventStoreStackProps) {
    super(scope, id, props);

    const { environment } = props;

    // Create the main event store table
    this.eventStoreTable = new dynamodb.Table(this, 'EventStore', {
      tableName: `${environment}-EventStore`,
      partitionKey: {
        name: 'PK',
        type: dynamodb.AttributeType.STRING,
      },
      sortKey: {
        name: 'SK',
        type: dynamodb.AttributeType.STRING,
      },
      billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
      removalPolicy: cdk.RemovalPolicy.RETAIN, // Don't delete events on stack destroy
      pointInTimeRecoverySpecification: { pointInTimeRecoveryEnabled: true },

      // Enable DynamoDB Streams for future event handlers/projections
      stream: dynamodb.StreamViewType.NEW_IMAGE,
    });

    // GSI for querying events by type (useful for projections and analytics)
    this.eventStoreTable.addGlobalSecondaryIndex({
      indexName: 'EventsByType',
      partitionKey: {
        name: 'EventType',
        type: dynamodb.AttributeType.STRING,
      },
      sortKey: {
        name: 'Timestamp',
        type: dynamodb.AttributeType.NUMBER,
      },
      projectionType: dynamodb.ProjectionType.ALL,
    });

    // Output the table name and ARN for use in application configuration
    new cdk.CfnOutput(this, 'EventStoreTableName', {
      value: this.eventStoreTable.tableName,
      description: 'Name of the EventStore DynamoDB table',
      exportName: `${environment}-EventStoreTableName`,
    });

    new cdk.CfnOutput(this, 'EventStoreTableArn', {
      value: this.eventStoreTable.tableArn,
      description: 'ARN of the EventStore DynamoDB table',
      exportName: `${environment}-EventStoreTableArn`,
    });

    new cdk.CfnOutput(this, 'EventStoreStreamArn', {
      value: this.eventStoreTable.tableStreamArn || '',
      description: 'ARN of the EventStore DynamoDB Stream',
      exportName: `${environment}-EventStoreStreamArn`,
    });
  }
}
