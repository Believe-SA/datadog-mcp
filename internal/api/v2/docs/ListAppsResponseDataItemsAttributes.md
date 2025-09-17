# ListAppsResponseDataItemsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | A human-readable description for the app. | [optional] 
**Favorite** | Pointer to **bool** | Whether the app is marked as a favorite by the current user. | [optional] 
**Name** | Pointer to **string** | The name of the app. | [optional] 
**SelfService** | Pointer to **bool** | Whether the app is enabled for use in the Datadog self-service hub. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags for the app, which can be used to filter apps. | [optional] 

## Methods

### NewListAppsResponseDataItemsAttributes

`func NewListAppsResponseDataItemsAttributes() *ListAppsResponseDataItemsAttributes`

NewListAppsResponseDataItemsAttributes instantiates a new ListAppsResponseDataItemsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAppsResponseDataItemsAttributesWithDefaults

`func NewListAppsResponseDataItemsAttributesWithDefaults() *ListAppsResponseDataItemsAttributes`

NewListAppsResponseDataItemsAttributesWithDefaults instantiates a new ListAppsResponseDataItemsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *ListAppsResponseDataItemsAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ListAppsResponseDataItemsAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ListAppsResponseDataItemsAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ListAppsResponseDataItemsAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetFavorite

`func (o *ListAppsResponseDataItemsAttributes) GetFavorite() bool`

GetFavorite returns the Favorite field if non-nil, zero value otherwise.

### GetFavoriteOk

`func (o *ListAppsResponseDataItemsAttributes) GetFavoriteOk() (*bool, bool)`

GetFavoriteOk returns a tuple with the Favorite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFavorite

`func (o *ListAppsResponseDataItemsAttributes) SetFavorite(v bool)`

SetFavorite sets Favorite field to given value.

### HasFavorite

`func (o *ListAppsResponseDataItemsAttributes) HasFavorite() bool`

HasFavorite returns a boolean if a field has been set.

### GetName

`func (o *ListAppsResponseDataItemsAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListAppsResponseDataItemsAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListAppsResponseDataItemsAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ListAppsResponseDataItemsAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSelfService

`func (o *ListAppsResponseDataItemsAttributes) GetSelfService() bool`

GetSelfService returns the SelfService field if non-nil, zero value otherwise.

### GetSelfServiceOk

`func (o *ListAppsResponseDataItemsAttributes) GetSelfServiceOk() (*bool, bool)`

GetSelfServiceOk returns a tuple with the SelfService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfService

`func (o *ListAppsResponseDataItemsAttributes) SetSelfService(v bool)`

SetSelfService sets SelfService field to given value.

### HasSelfService

`func (o *ListAppsResponseDataItemsAttributes) HasSelfService() bool`

HasSelfService returns a boolean if a field has been set.

### GetTags

`func (o *ListAppsResponseDataItemsAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ListAppsResponseDataItemsAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ListAppsResponseDataItemsAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ListAppsResponseDataItemsAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


