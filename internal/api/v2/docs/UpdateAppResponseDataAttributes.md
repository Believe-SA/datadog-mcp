# UpdateAppResponseDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Components** | Pointer to [**[]ComponentGrid**](ComponentGrid.md) | The UI components that make up the app. | [optional] 
**Description** | Pointer to **string** | The human-readable description for the app. | [optional] 
**Favorite** | Pointer to **bool** | Whether the app is marked as a favorite by the current user. | [optional] 
**Name** | Pointer to **string** | The name of the app. | [optional] 
**Queries** | Pointer to [**[]Query**](Query.md) | An array of queries, such as external actions and state variables, that the app uses. | [optional] 
**RootInstanceName** | Pointer to **string** | The name of the root component of the app. This must be a &#x60;grid&#x60; component that contains all other components. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags for the app, which can be used to filter apps. | [optional] 

## Methods

### NewUpdateAppResponseDataAttributes

`func NewUpdateAppResponseDataAttributes() *UpdateAppResponseDataAttributes`

NewUpdateAppResponseDataAttributes instantiates a new UpdateAppResponseDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAppResponseDataAttributesWithDefaults

`func NewUpdateAppResponseDataAttributesWithDefaults() *UpdateAppResponseDataAttributes`

NewUpdateAppResponseDataAttributesWithDefaults instantiates a new UpdateAppResponseDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponents

`func (o *UpdateAppResponseDataAttributes) GetComponents() []ComponentGrid`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *UpdateAppResponseDataAttributes) GetComponentsOk() (*[]ComponentGrid, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *UpdateAppResponseDataAttributes) SetComponents(v []ComponentGrid)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *UpdateAppResponseDataAttributes) HasComponents() bool`

HasComponents returns a boolean if a field has been set.

### GetDescription

`func (o *UpdateAppResponseDataAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateAppResponseDataAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateAppResponseDataAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateAppResponseDataAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetFavorite

`func (o *UpdateAppResponseDataAttributes) GetFavorite() bool`

GetFavorite returns the Favorite field if non-nil, zero value otherwise.

### GetFavoriteOk

`func (o *UpdateAppResponseDataAttributes) GetFavoriteOk() (*bool, bool)`

GetFavoriteOk returns a tuple with the Favorite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFavorite

`func (o *UpdateAppResponseDataAttributes) SetFavorite(v bool)`

SetFavorite sets Favorite field to given value.

### HasFavorite

`func (o *UpdateAppResponseDataAttributes) HasFavorite() bool`

HasFavorite returns a boolean if a field has been set.

### GetName

`func (o *UpdateAppResponseDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateAppResponseDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateAppResponseDataAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateAppResponseDataAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQueries

`func (o *UpdateAppResponseDataAttributes) GetQueries() []Query`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *UpdateAppResponseDataAttributes) GetQueriesOk() (*[]Query, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *UpdateAppResponseDataAttributes) SetQueries(v []Query)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *UpdateAppResponseDataAttributes) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetRootInstanceName

`func (o *UpdateAppResponseDataAttributes) GetRootInstanceName() string`

GetRootInstanceName returns the RootInstanceName field if non-nil, zero value otherwise.

### GetRootInstanceNameOk

`func (o *UpdateAppResponseDataAttributes) GetRootInstanceNameOk() (*string, bool)`

GetRootInstanceNameOk returns a tuple with the RootInstanceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootInstanceName

`func (o *UpdateAppResponseDataAttributes) SetRootInstanceName(v string)`

SetRootInstanceName sets RootInstanceName field to given value.

### HasRootInstanceName

`func (o *UpdateAppResponseDataAttributes) HasRootInstanceName() bool`

HasRootInstanceName returns a boolean if a field has been set.

### GetTags

`func (o *UpdateAppResponseDataAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *UpdateAppResponseDataAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *UpdateAppResponseDataAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *UpdateAppResponseDataAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


