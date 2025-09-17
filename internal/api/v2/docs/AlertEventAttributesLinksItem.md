# AlertEventAttributesLinksItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to [**AlertEventAttributesLinksItemCategory**](AlertEventAttributesLinksItemCategory.md) |  | [optional] 
**Title** | Pointer to **string** | The display text of the link. | [optional] 
**Url** | Pointer to **string** | The URL of the link. | [optional] 

## Methods

### NewAlertEventAttributesLinksItem

`func NewAlertEventAttributesLinksItem() *AlertEventAttributesLinksItem`

NewAlertEventAttributesLinksItem instantiates a new AlertEventAttributesLinksItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertEventAttributesLinksItemWithDefaults

`func NewAlertEventAttributesLinksItemWithDefaults() *AlertEventAttributesLinksItem`

NewAlertEventAttributesLinksItemWithDefaults instantiates a new AlertEventAttributesLinksItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *AlertEventAttributesLinksItem) GetCategory() AlertEventAttributesLinksItemCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *AlertEventAttributesLinksItem) GetCategoryOk() (*AlertEventAttributesLinksItemCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *AlertEventAttributesLinksItem) SetCategory(v AlertEventAttributesLinksItemCategory)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *AlertEventAttributesLinksItem) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetTitle

`func (o *AlertEventAttributesLinksItem) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AlertEventAttributesLinksItem) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AlertEventAttributesLinksItem) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *AlertEventAttributesLinksItem) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *AlertEventAttributesLinksItem) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *AlertEventAttributesLinksItem) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *AlertEventAttributesLinksItem) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *AlertEventAttributesLinksItem) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


