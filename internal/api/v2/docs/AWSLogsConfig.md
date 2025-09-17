# AWSLogsConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LambdaForwarder** | Pointer to [**AWSLambdaForwarderConfig**](AWSLambdaForwarderConfig.md) |  | [optional] 

## Methods

### NewAWSLogsConfig

`func NewAWSLogsConfig() *AWSLogsConfig`

NewAWSLogsConfig instantiates a new AWSLogsConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLogsConfigWithDefaults

`func NewAWSLogsConfigWithDefaults() *AWSLogsConfig`

NewAWSLogsConfigWithDefaults instantiates a new AWSLogsConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLambdaForwarder

`func (o *AWSLogsConfig) GetLambdaForwarder() AWSLambdaForwarderConfig`

GetLambdaForwarder returns the LambdaForwarder field if non-nil, zero value otherwise.

### GetLambdaForwarderOk

`func (o *AWSLogsConfig) GetLambdaForwarderOk() (*AWSLambdaForwarderConfig, bool)`

GetLambdaForwarderOk returns a tuple with the LambdaForwarder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLambdaForwarder

`func (o *AWSLogsConfig) SetLambdaForwarder(v AWSLambdaForwarderConfig)`

SetLambdaForwarder sets LambdaForwarder field to given value.

### HasLambdaForwarder

`func (o *AWSLogsConfig) HasLambdaForwarder() bool`

HasLambdaForwarder returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


