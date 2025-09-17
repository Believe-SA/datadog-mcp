# AWSLogsServicesResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LogsServices** | **[]string** | List of AWS services that can send logs to Datadog | 

## Methods

### NewAWSLogsServicesResponseAttributes

`func NewAWSLogsServicesResponseAttributes(logsServices []string, ) *AWSLogsServicesResponseAttributes`

NewAWSLogsServicesResponseAttributes instantiates a new AWSLogsServicesResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLogsServicesResponseAttributesWithDefaults

`func NewAWSLogsServicesResponseAttributesWithDefaults() *AWSLogsServicesResponseAttributes`

NewAWSLogsServicesResponseAttributesWithDefaults instantiates a new AWSLogsServicesResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogsServices

`func (o *AWSLogsServicesResponseAttributes) GetLogsServices() []string`

GetLogsServices returns the LogsServices field if non-nil, zero value otherwise.

### GetLogsServicesOk

`func (o *AWSLogsServicesResponseAttributes) GetLogsServicesOk() (*[]string, bool)`

GetLogsServicesOk returns a tuple with the LogsServices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogsServices

`func (o *AWSLogsServicesResponseAttributes) SetLogsServices(v []string)`

SetLogsServices sets LogsServices field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


