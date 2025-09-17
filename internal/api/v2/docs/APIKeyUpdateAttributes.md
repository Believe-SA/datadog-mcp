# APIKeyUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | The APIKeyUpdateAttributes category. | [optional] 
**Name** | **string** | Name of the API key. | 
**RemoteConfigReadEnabled** | Pointer to **bool** | The APIKeyUpdateAttributes remote_config_read_enabled. | [optional] 

## Methods

### NewAPIKeyUpdateAttributes

`func NewAPIKeyUpdateAttributes(name string, ) *APIKeyUpdateAttributes`

NewAPIKeyUpdateAttributes instantiates a new APIKeyUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIKeyUpdateAttributesWithDefaults

`func NewAPIKeyUpdateAttributesWithDefaults() *APIKeyUpdateAttributes`

NewAPIKeyUpdateAttributesWithDefaults instantiates a new APIKeyUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *APIKeyUpdateAttributes) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *APIKeyUpdateAttributes) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *APIKeyUpdateAttributes) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *APIKeyUpdateAttributes) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetName

`func (o *APIKeyUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *APIKeyUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *APIKeyUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRemoteConfigReadEnabled

`func (o *APIKeyUpdateAttributes) GetRemoteConfigReadEnabled() bool`

GetRemoteConfigReadEnabled returns the RemoteConfigReadEnabled field if non-nil, zero value otherwise.

### GetRemoteConfigReadEnabledOk

`func (o *APIKeyUpdateAttributes) GetRemoteConfigReadEnabledOk() (*bool, bool)`

GetRemoteConfigReadEnabledOk returns a tuple with the RemoteConfigReadEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoteConfigReadEnabled

`func (o *APIKeyUpdateAttributes) SetRemoteConfigReadEnabled(v bool)`

SetRemoteConfigReadEnabled sets RemoteConfigReadEnabled field to given value.

### HasRemoteConfigReadEnabled

`func (o *APIKeyUpdateAttributes) HasRemoteConfigReadEnabled() bool`

HasRemoteConfigReadEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


