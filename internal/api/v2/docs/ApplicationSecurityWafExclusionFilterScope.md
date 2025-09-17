# ApplicationSecurityWafExclusionFilterScope

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Env** | Pointer to **string** | Deploy on this environment. | [optional] 
**Service** | Pointer to **string** | Deploy on this service. | [optional] 

## Methods

### NewApplicationSecurityWafExclusionFilterScope

`func NewApplicationSecurityWafExclusionFilterScope() *ApplicationSecurityWafExclusionFilterScope`

NewApplicationSecurityWafExclusionFilterScope instantiates a new ApplicationSecurityWafExclusionFilterScope object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterScopeWithDefaults

`func NewApplicationSecurityWafExclusionFilterScopeWithDefaults() *ApplicationSecurityWafExclusionFilterScope`

NewApplicationSecurityWafExclusionFilterScopeWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterScope object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnv

`func (o *ApplicationSecurityWafExclusionFilterScope) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *ApplicationSecurityWafExclusionFilterScope) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *ApplicationSecurityWafExclusionFilterScope) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *ApplicationSecurityWafExclusionFilterScope) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetService

`func (o *ApplicationSecurityWafExclusionFilterScope) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *ApplicationSecurityWafExclusionFilterScope) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *ApplicationSecurityWafExclusionFilterScope) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *ApplicationSecurityWafExclusionFilterScope) HasService() bool`

HasService returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


