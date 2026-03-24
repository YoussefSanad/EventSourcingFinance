#!/usr/bin/env node
import 'source-map-support/register';
import * as cdk from 'aws-cdk-lib';
import { EventStoreStack } from '../lib/eventstore-stack';
import { ApiStack } from '../lib/api-stack';
import { ProjectionsStack } from '../lib/projections-stack';
import { GithubOidcStack } from '../lib/github-oidc-stack';

const app = new cdk.App();

// One-time bootstrap stack — deploy once per AWS account, not per environment.
// Run: DEPLOY_ENV=staging npx cdk deploy EventSourcingFinance-GithubOidc
new GithubOidcStack(app, 'EventSourcingFinance-GithubOidc', {
  env: {
    account: process.env.CDK_DEFAULT_ACCOUNT,
    region: process.env.CDK_DEFAULT_REGION || 'us-east-1',
  },
  githubRepo: process.env.GITHUB_REPO ?? 'YOUR_ORG/EventSourcingFinance',
  description: 'Event Sourcing Finance - GitHub Actions OIDC IAM role',
});

const deployEnv = (process.env.DEPLOY_ENV ?? 'staging') as 'staging' | 'production';

const env = {
  account: process.env.CDK_DEFAULT_ACCOUNT,
  region: process.env.CDK_DEFAULT_REGION || 'us-east-1',
};

const eventStoreStack = new EventStoreStack(app, `EventSourcingFinance-${deployEnv}-EventStore`, {
  env,
  environment: deployEnv,
  description: `Event Sourcing Finance - DynamoDB Event Store (${deployEnv})`,
});

const projectionsStack = new ProjectionsStack(app, `EventSourcingFinance-${deployEnv}-Projections`, {
  env,
  environment: deployEnv,
  description: `Event Sourcing Finance - CQRS Projections (${deployEnv})`,
  eventStoreTable: eventStoreStack.eventStoreTable,
});

new ApiStack(app, `EventSourcingFinance-${deployEnv}-Api`, {
  env,
  environment: deployEnv,
  description: `Event Sourcing Finance - REST API (${deployEnv})`,
  eventStoreTable: eventStoreStack.eventStoreTable,
  accountsTable: projectionsStack.accountsTable,
});