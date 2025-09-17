# AwsOnDemandCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arn** | **string** | The arn of the resource to scan. Agentless supports the scan of EC2 instances, lambda functions, AMI, ECR, RDS and S3 buckets. | 

## Methods

### NewAwsOnDemandCreateAttributes

`func NewAwsOnDemandCreateAttributes(arn string, ) *AwsOnDemandCreateAttributes`

NewAwsOnDemandCreateAttributes instantiates a new AwsOnDemandCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsOnDemandCreateAttributesWithDefaults

`func NewAwsOnDemandCreateAttributesWithDefaults() *AwsOnDemandCreateAttributes`

NewAwsOnDemandCreateAttributesWithDefaults instantiates a new AwsOnDemandCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArn

`func (o *AwsOnDemandCreateAttributes) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *AwsOnDemandCreateAttributes) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *AwsOnDemandCreateAttributes) SetArn(v string)`

SetArn sets Arn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


