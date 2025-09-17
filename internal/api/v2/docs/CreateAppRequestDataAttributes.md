# CreateAppRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Components** | Pointer to [**[]ComponentGrid**](ComponentGrid.md) | The UI components that make up the app. | [optional] 
**Description** | Pointer to **string** | A human-readable description for the app. | [optional] 
**Name** | Pointer to **string** | The name of the app. | [optional] 
**Queries** | Pointer to [**[]Query**](Query.md) | An array of queries, such as external actions and state variables, that the app uses. | [optional] 
**RootInstanceName** | Pointer to **string** | The name of the root component of the app. This must be a &#x60;grid&#x60; component that contains all other components. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags for the app, which can be used to filter apps. | [optional] 

## Methods

### NewCreateAppRequestDataAttributes

`func NewCreateAppRequestDataAttributes() *CreateAppRequestDataAttributes`

NewCreateAppRequestDataAttributes instantiates a new CreateAppRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAppRequestDataAttributesWithDefaults

`func NewCreateAppRequestDataAttributesWithDefaults() *CreateAppRequestDataAttributes`

NewCreateAppRequestDataAttributesWithDefaults instantiates a new CreateAppRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponents

`func (o *CreateAppRequestDataAttributes) GetComponents() []ComponentGrid`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *CreateAppRequestDataAttributes) GetComponentsOk() (*[]ComponentGrid, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *CreateAppRequestDataAttributes) SetComponents(v []ComponentGrid)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *CreateAppRequestDataAttributes) HasComponents() bool`

HasComponents returns a boolean if a field has been set.

### GetDescription

`func (o *CreateAppRequestDataAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateAppRequestDataAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateAppRequestDataAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateAppRequestDataAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *CreateAppRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateAppRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateAppRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateAppRequestDataAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQueries

`func (o *CreateAppRequestDataAttributes) GetQueries() []Query`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *CreateAppRequestDataAttributes) GetQueriesOk() (*[]Query, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *CreateAppRequestDataAttributes) SetQueries(v []Query)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *CreateAppRequestDataAttributes) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetRootInstanceName

`func (o *CreateAppRequestDataAttributes) GetRootInstanceName() string`

GetRootInstanceName returns the RootInstanceName field if non-nil, zero value otherwise.

### GetRootInstanceNameOk

`func (o *CreateAppRequestDataAttributes) GetRootInstanceNameOk() (*string, bool)`

GetRootInstanceNameOk returns a tuple with the RootInstanceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootInstanceName

`func (o *CreateAppRequestDataAttributes) SetRootInstanceName(v string)`

SetRootInstanceName sets RootInstanceName field to given value.

### HasRootInstanceName

`func (o *CreateAppRequestDataAttributes) HasRootInstanceName() bool`

HasRootInstanceName returns a boolean if a field has been set.

### GetTags

`func (o *CreateAppRequestDataAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CreateAppRequestDataAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CreateAppRequestDataAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CreateAppRequestDataAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


