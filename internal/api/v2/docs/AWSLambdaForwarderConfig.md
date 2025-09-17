# AWSLambdaForwarderConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lambdas** | Pointer to **[]string** | List of Datadog Lambda Log Forwarder ARNs in your AWS account. Defaults to &#x60;[]&#x60;. | [optional] 
**LogSourceConfig** | Pointer to [**AWSLambdaForwarderConfigLogSourceConfig**](AWSLambdaForwarderConfigLogSourceConfig.md) |  | [optional] 
**Sources** | Pointer to **[]string** | List of service IDs set to enable automatic log collection. Discover the list of available services with the [Get list of AWS log ready services](https://docs.datadoghq.com/api/latest/aws-logs-integration/#get-list-of-aws-log-ready-services) endpoint. | [optional] 

## Methods

### NewAWSLambdaForwarderConfig

`func NewAWSLambdaForwarderConfig() *AWSLambdaForwarderConfig`

NewAWSLambdaForwarderConfig instantiates a new AWSLambdaForwarderConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLambdaForwarderConfigWithDefaults

`func NewAWSLambdaForwarderConfigWithDefaults() *AWSLambdaForwarderConfig`

NewAWSLambdaForwarderConfigWithDefaults instantiates a new AWSLambdaForwarderConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLambdas

`func (o *AWSLambdaForwarderConfig) GetLambdas() []string`

GetLambdas returns the Lambdas field if non-nil, zero value otherwise.

### GetLambdasOk

`func (o *AWSLambdaForwarderConfig) GetLambdasOk() (*[]string, bool)`

GetLambdasOk returns a tuple with the Lambdas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLambdas

`func (o *AWSLambdaForwarderConfig) SetLambdas(v []string)`

SetLambdas sets Lambdas field to given value.

### HasLambdas

`func (o *AWSLambdaForwarderConfig) HasLambdas() bool`

HasLambdas returns a boolean if a field has been set.

### GetLogSourceConfig

`func (o *AWSLambdaForwarderConfig) GetLogSourceConfig() AWSLambdaForwarderConfigLogSourceConfig`

GetLogSourceConfig returns the LogSourceConfig field if non-nil, zero value otherwise.

### GetLogSourceConfigOk

`func (o *AWSLambdaForwarderConfig) GetLogSourceConfigOk() (*AWSLambdaForwarderConfigLogSourceConfig, bool)`

GetLogSourceConfigOk returns a tuple with the LogSourceConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogSourceConfig

`func (o *AWSLambdaForwarderConfig) SetLogSourceConfig(v AWSLambdaForwarderConfigLogSourceConfig)`

SetLogSourceConfig sets LogSourceConfig field to given value.

### HasLogSourceConfig

`func (o *AWSLambdaForwarderConfig) HasLogSourceConfig() bool`

HasLogSourceConfig returns a boolean if a field has been set.

### GetSources

`func (o *AWSLambdaForwarderConfig) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *AWSLambdaForwarderConfig) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *AWSLambdaForwarderConfig) SetSources(v []string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *AWSLambdaForwarderConfig) HasSources() bool`

HasSources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


