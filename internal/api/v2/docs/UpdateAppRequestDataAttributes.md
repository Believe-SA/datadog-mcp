# UpdateAppRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Components** | Pointer to [**[]ComponentGrid**](ComponentGrid.md) | The new UI components that make up the app. If this field is set, all existing components are replaced with the new components under this field. | [optional] 
**Description** | Pointer to **string** | The new human-readable description for the app. | [optional] 
**Name** | Pointer to **string** | The new name of the app. | [optional] 
**Queries** | Pointer to [**[]Query**](Query.md) | The new array of queries, such as external actions and state variables, that the app uses. If this field is set, all existing queries are replaced with the new queries under this field. | [optional] 
**RootInstanceName** | Pointer to **string** | The new name of the root component of the app. This must be a &#x60;grid&#x60; component that contains all other components. | [optional] 
**Tags** | Pointer to **[]string** | The new list of tags for the app, which can be used to filter apps. If this field is set, any existing tags not included in the request are removed. | [optional] 

## Methods

### NewUpdateAppRequestDataAttributes

`func NewUpdateAppRequestDataAttributes() *UpdateAppRequestDataAttributes`

NewUpdateAppRequestDataAttributes instantiates a new UpdateAppRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAppRequestDataAttributesWithDefaults

`func NewUpdateAppRequestDataAttributesWithDefaults() *UpdateAppRequestDataAttributes`

NewUpdateAppRequestDataAttributesWithDefaults instantiates a new UpdateAppRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponents

`func (o *UpdateAppRequestDataAttributes) GetComponents() []ComponentGrid`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *UpdateAppRequestDataAttributes) GetComponentsOk() (*[]ComponentGrid, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *UpdateAppRequestDataAttributes) SetComponents(v []ComponentGrid)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *UpdateAppRequestDataAttributes) HasComponents() bool`

HasComponents returns a boolean if a field has been set.

### GetDescription

`func (o *UpdateAppRequestDataAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateAppRequestDataAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateAppRequestDataAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateAppRequestDataAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *UpdateAppRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateAppRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateAppRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateAppRequestDataAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQueries

`func (o *UpdateAppRequestDataAttributes) GetQueries() []Query`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *UpdateAppRequestDataAttributes) GetQueriesOk() (*[]Query, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *UpdateAppRequestDataAttributes) SetQueries(v []Query)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *UpdateAppRequestDataAttributes) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetRootInstanceName

`func (o *UpdateAppRequestDataAttributes) GetRootInstanceName() string`

GetRootInstanceName returns the RootInstanceName field if non-nil, zero value otherwise.

### GetRootInstanceNameOk

`func (o *UpdateAppRequestDataAttributes) GetRootInstanceNameOk() (*string, bool)`

GetRootInstanceNameOk returns a tuple with the RootInstanceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootInstanceName

`func (o *UpdateAppRequestDataAttributes) SetRootInstanceName(v string)`

SetRootInstanceName sets RootInstanceName field to given value.

### HasRootInstanceName

`func (o *UpdateAppRequestDataAttributes) HasRootInstanceName() bool`

HasRootInstanceName returns a boolean if a field has been set.

### GetTags

`func (o *UpdateAppRequestDataAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *UpdateAppRequestDataAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *UpdateAppRequestDataAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *UpdateAppRequestDataAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


