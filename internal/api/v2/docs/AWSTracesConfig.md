# AWSTracesConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**XrayServices** | Pointer to [**XRayServicesList**](XRayServicesList.md) |  | [optional] 

## Methods

### NewAWSTracesConfig

`func NewAWSTracesConfig() *AWSTracesConfig`

NewAWSTracesConfig instantiates a new AWSTracesConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSTracesConfigWithDefaults

`func NewAWSTracesConfigWithDefaults() *AWSTracesConfig`

NewAWSTracesConfigWithDefaults instantiates a new AWSTracesConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetXrayServices

`func (o *AWSTracesConfig) GetXrayServices() XRayServicesList`

GetXrayServices returns the XrayServices field if non-nil, zero value otherwise.

### GetXrayServicesOk

`func (o *AWSTracesConfig) GetXrayServicesOk() (*XRayServicesList, bool)`

GetXrayServicesOk returns a tuple with the XrayServices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetXrayServices

`func (o *AWSTracesConfig) SetXrayServices(v XRayServicesList)`

SetXrayServices sets XrayServices field to given value.

### HasXrayServices

`func (o *AWSTracesConfig) HasXrayServices() bool`

HasXrayServices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


