# PartialAPIKeyAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | The category of the API key. | [optional] 
**CreatedAt** | Pointer to **string** | Creation date of the API key. | [optional] [readonly] 
**Last4** | Pointer to **string** | The last four characters of the API key. | [optional] [readonly] 
**ModifiedAt** | Pointer to **string** | Date the API key was last modified. | [optional] [readonly] 
**Name** | Pointer to **string** | Name of the API key. | [optional] 
**RemoteConfigReadEnabled** | Pointer to **bool** | The remote config read enabled status. | [optional] 

## Methods

### NewPartialAPIKeyAttributes

`func NewPartialAPIKeyAttributes() *PartialAPIKeyAttributes`

NewPartialAPIKeyAttributes instantiates a new PartialAPIKeyAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPartialAPIKeyAttributesWithDefaults

`func NewPartialAPIKeyAttributesWithDefaults() *PartialAPIKeyAttributes`

NewPartialAPIKeyAttributesWithDefaults instantiates a new PartialAPIKeyAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *PartialAPIKeyAttributes) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *PartialAPIKeyAttributes) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *PartialAPIKeyAttributes) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *PartialAPIKeyAttributes) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetCreatedAt

`func (o *PartialAPIKeyAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PartialAPIKeyAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PartialAPIKeyAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *PartialAPIKeyAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetLast4

`func (o *PartialAPIKeyAttributes) GetLast4() string`

GetLast4 returns the Last4 field if non-nil, zero value otherwise.

### GetLast4Ok

`func (o *PartialAPIKeyAttributes) GetLast4Ok() (*string, bool)`

GetLast4Ok returns a tuple with the Last4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLast4

`func (o *PartialAPIKeyAttributes) SetLast4(v string)`

SetLast4 sets Last4 field to given value.

### HasLast4

`func (o *PartialAPIKeyAttributes) HasLast4() bool`

HasLast4 returns a boolean if a field has been set.

### GetModifiedAt

`func (o *PartialAPIKeyAttributes) GetModifiedAt() string`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *PartialAPIKeyAttributes) GetModifiedAtOk() (*string, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *PartialAPIKeyAttributes) SetModifiedAt(v string)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *PartialAPIKeyAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetName

`func (o *PartialAPIKeyAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PartialAPIKeyAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PartialAPIKeyAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PartialAPIKeyAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRemoteConfigReadEnabled

`func (o *PartialAPIKeyAttributes) GetRemoteConfigReadEnabled() bool`

GetRemoteConfigReadEnabled returns the RemoteConfigReadEnabled field if non-nil, zero value otherwise.

### GetRemoteConfigReadEnabledOk

`func (o *PartialAPIKeyAttributes) GetRemoteConfigReadEnabledOk() (*bool, bool)`

GetRemoteConfigReadEnabledOk returns a tuple with the RemoteConfigReadEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoteConfigReadEnabled

`func (o *PartialAPIKeyAttributes) SetRemoteConfigReadEnabled(v bool)`

SetRemoteConfigReadEnabled sets RemoteConfigReadEnabled field to given value.

### HasRemoteConfigReadEnabled

`func (o *PartialAPIKeyAttributes) HasRemoteConfigReadEnabled() bool`

HasRemoteConfigReadEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


