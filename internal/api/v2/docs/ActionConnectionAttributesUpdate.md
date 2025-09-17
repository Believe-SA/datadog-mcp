# ActionConnectionAttributesUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Integration** | Pointer to [**ActionConnectionIntegrationUpdate**](ActionConnectionIntegrationUpdate.md) |  | [optional] 
**Name** | Pointer to **string** | Name of the connection | [optional] 

## Methods

### NewActionConnectionAttributesUpdate

`func NewActionConnectionAttributesUpdate() *ActionConnectionAttributesUpdate`

NewActionConnectionAttributesUpdate instantiates a new ActionConnectionAttributesUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionConnectionAttributesUpdateWithDefaults

`func NewActionConnectionAttributesUpdateWithDefaults() *ActionConnectionAttributesUpdate`

NewActionConnectionAttributesUpdateWithDefaults instantiates a new ActionConnectionAttributesUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegration

`func (o *ActionConnectionAttributesUpdate) GetIntegration() ActionConnectionIntegrationUpdate`

GetIntegration returns the Integration field if non-nil, zero value otherwise.

### GetIntegrationOk

`func (o *ActionConnectionAttributesUpdate) GetIntegrationOk() (*ActionConnectionIntegrationUpdate, bool)`

GetIntegrationOk returns a tuple with the Integration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegration

`func (o *ActionConnectionAttributesUpdate) SetIntegration(v ActionConnectionIntegrationUpdate)`

SetIntegration sets Integration field to given value.

### HasIntegration

`func (o *ActionConnectionAttributesUpdate) HasIntegration() bool`

HasIntegration returns a boolean if a field has been set.

### GetName

`func (o *ActionConnectionAttributesUpdate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActionConnectionAttributesUpdate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActionConnectionAttributesUpdate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ActionConnectionAttributesUpdate) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


