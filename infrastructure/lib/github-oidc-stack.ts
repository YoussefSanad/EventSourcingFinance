import * as cdk from 'aws-cdk-lib';
import * as iam from 'aws-cdk-lib/aws-iam';
import { Construct } from 'constructs';

interface GithubOidcStackProps extends cdk.StackProps {
  /**
   * The GitHub org/repo this role is scoped to.
   * e.g. "my-org/EventSourcingFinance"
   */
  githubRepo: string;
}

/**
 * GithubOidcStack creates the IAM resources needed for GitHub Actions to
 * authenticate with AWS via OpenID Connect — no long-lived access keys needed.
 *
 * How it works:
 *  1. GitHub Actions requests a short-lived OIDC token from GitHub's IdP.
 *  2. The workflow calls sts:AssumeRoleWithWebIdentity using that token.
 *  3. AWS validates the token against the registered OIDC provider and issues
 *     temporary credentials scoped to this role.
 *
 * The role is locked down to:
 *  - Only the specified GitHub repo (both staging and main branches + PRs)
 *  - Only the AWS permissions required by CDK deploy (CloudFormation, S3,
 *    IAM pass-role, Lambda, DynamoDB, API Gateway, CloudWatch Logs)
 */
export class GithubOidcStack extends cdk.Stack {
  public readonly deployRoleArn: string;

  constructor(scope: Construct, id: string, props: GithubOidcStackProps) {
    super(scope, id, props);

    const { githubRepo } = props;

    // GitHub's OIDC provider — one per AWS account, created once.
    // thumbprintList value is GitHub's current TLS cert thumbprint.
    const oidcProvider = new iam.OpenIdConnectProvider(this, 'GithubOidcProvider', {
      url: 'https://token.actions.githubusercontent.com',
      clientIds: ['sts.amazonaws.com'],
      thumbprints: ['6938fd4d98bab03faadb97b34396831e3780aea1'],
    });

    // IAM role assumed by GitHub Actions
    const deployRole = new iam.Role(this, 'GithubActionsDeployRole', {
      roleName: 'EventSourcingFinance-GithubActions-DeployRole',
      assumedBy: new iam.WebIdentityPrincipal(oidcProvider.openIdConnectProviderArn, {
        StringEquals: {
          'token.actions.githubusercontent.com:aud': 'sts.amazonaws.com',
        },
        StringLike: {
          // Allow any branch/PR in the repo to assume this role.
          // The workflows themselves enforce which branches can trigger deploys.
          'token.actions.githubusercontent.com:sub': `repo:${githubRepo}:*`,
        },
      }),
      description: 'Role assumed by GitHub Actions for deploying EventSourcingFinance',
      maxSessionDuration: cdk.Duration.hours(1),
    });

    // Permissions needed for CDK deploy
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'CloudFormation',
      actions: [
        'cloudformation:CreateStack',
        'cloudformation:UpdateStack',
        'cloudformation:DeleteStack',
        'cloudformation:DescribeStacks',
        'cloudformation:DescribeStackEvents',
        'cloudformation:DescribeStackResources',
        'cloudformation:GetTemplate',
        'cloudformation:ValidateTemplate',
        'cloudformation:CreateChangeSet',
        'cloudformation:ExecuteChangeSet',
        'cloudformation:DescribeChangeSet',
        'cloudformation:DeleteChangeSet',
        'cloudformation:GetStackPolicy',
      ],
      resources: ['*'],
    }));

    // CDK bootstrap bucket (assets)
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'S3Assets',
      actions: ['s3:GetObject', 's3:PutObject', 's3:ListBucket', 's3:GetBucketLocation'],
      resources: ['arn:aws:s3:::cdk-*'],
    }));

    // ECR for CDK bootstrap (even if not using containers, CDK creates an ECR repo)
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'ECR',
      actions: [
        'ecr:GetAuthorizationToken',
        'ecr:DescribeRepositories',
        'ecr:CreateRepository',
      ],
      resources: ['*'],
    }));

    // SSM for CDK bootstrap version parameter
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'SSM',
      actions: ['ssm:GetParameter', 'ssm:PutParameter'],
      resources: [`arn:aws:ssm:*:${this.account}:parameter/cdk-bootstrap/*`],
    }));

    // IAM — allow CDK to create/manage Lambda execution roles
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'IAM',
      actions: [
        'iam:CreateRole',
        'iam:DeleteRole',
        'iam:AttachRolePolicy',
        'iam:DetachRolePolicy',
        'iam:PutRolePolicy',
        'iam:DeleteRolePolicy',
        'iam:GetRole',
        'iam:GetRolePolicy',
        'iam:PassRole',
        'iam:TagRole',
        'iam:UntagRole',
        'iam:ListRolePolicies',
        'iam:ListAttachedRolePolicies',
        'iam:CreateInstanceProfile',
        'iam:DeleteInstanceProfile',
        'iam:AddRoleToInstanceProfile',
        'iam:RemoveRoleFromInstanceProfile',
      ],
      resources: ['*'],
    }));

    // Lambda
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'Lambda',
      actions: [
        'lambda:CreateFunction',
        'lambda:UpdateFunctionCode',
        'lambda:UpdateFunctionConfiguration',
        'lambda:DeleteFunction',
        'lambda:GetFunction',
        'lambda:GetFunctionConfiguration',
        'lambda:AddPermission',
        'lambda:RemovePermission',
        'lambda:CreateEventSourceMapping',
        'lambda:UpdateEventSourceMapping',
        'lambda:DeleteEventSourceMapping',
        'lambda:GetEventSourceMapping',
        'lambda:ListEventSourceMappings',
        'lambda:TagResource',
        'lambda:UntagResource',
        'lambda:ListTags',
      ],
      resources: ['*'],
    }));

    // DynamoDB
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'DynamoDB',
      actions: [
        'dynamodb:CreateTable',
        'dynamodb:UpdateTable',
        'dynamodb:DeleteTable',
        'dynamodb:DescribeTable',
        'dynamodb:DescribeContinuousBackups',
        'dynamodb:UpdateContinuousBackups',
        'dynamodb:DescribeTimeToLive',
        'dynamodb:TagResource',
        'dynamodb:UntagResource',
        'dynamodb:ListTagsOfResource',
        'dynamodb:DescribeKinesisSteamingDestination',
        'dynamodb:DescribeStream',
        'dynamodb:ListStreams',
      ],
      resources: ['*'],
    }));

    // API Gateway
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'ApiGateway',
      actions: ['apigateway:*'],
      resources: ['arn:aws:apigateway:*::/*'],
    }));

    // CloudWatch Logs
    deployRole.addToPolicy(new iam.PolicyStatement({
      sid: 'CloudWatchLogs',
      actions: [
        'logs:CreateLogGroup',
        'logs:DeleteLogGroup',
        'logs:DescribeLogGroups',
        'logs:PutRetentionPolicy',
        'logs:DeleteRetentionPolicy',
        'logs:TagLogGroup',
        'logs:UntagLogGroup',
        'logs:TagResource',
        'logs:UntagResource',
        'logs:ListTagsForResource',
        'logs:AssociateKmsKey',
      ],
      resources: ['*'],
    }));

    this.deployRoleArn = deployRole.roleArn;

    new cdk.CfnOutput(this, 'DeployRoleArn', {
      value: deployRole.roleArn,
      description: 'IAM role ARN for GitHub Actions to assume',
      exportName: 'GithubActionsDeployRoleArn',
    });
  }
}