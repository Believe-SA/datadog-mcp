# AlertEventCustomAttributesLinksItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | [**AlertEventCustomAttributesLinksItemsCategory**](AlertEventCustomAttributesLinksItemsCategory.md) |  | 
**Title** | Pointer to **string** | The display text of the link. Limited to 300 characters. | [optional] 
**Url** | **string** | The URL of the link. Limited to 2048 characters. | 

## Methods

### NewAlertEventCustomAttributesLinksItems

`func NewAlertEventCustomAttributesLinksItems(category AlertEventCustomAttributesLinksItemsCategory, url string, ) *AlertEventCustomAttributesLinksItems`

NewAlertEventCustomAttributesLinksItems instantiates a new AlertEventCustomAttributesLinksItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertEventCustomAttributesLinksItemsWithDefaults

`func NewAlertEventCustomAttributesLinksItemsWithDefaults() *AlertEventCustomAttributesLinksItems`

NewAlertEventCustomAttributesLinksItemsWithDefaults instantiates a new AlertEventCustomAttributesLinksItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *AlertEventCustomAttributesLinksItems) GetCategory() AlertEventCustomAttributesLinksItemsCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *AlertEventCustomAttributesLinksItems) GetCategoryOk() (*AlertEventCustomAttributesLinksItemsCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *AlertEventCustomAttributesLinksItems) SetCategory(v AlertEventCustomAttributesLinksItemsCategory)`

SetCategory sets Category field to given value.


### GetTitle

`func (o *AlertEventCustomAttributesLinksItems) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AlertEventCustomAttributesLinksItems) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AlertEventCustomAttributesLinksItems) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *AlertEventCustomAttributesLinksItems) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *AlertEventCustomAttributesLinksItems) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *AlertEventCustomAttributesLinksItems) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *AlertEventCustomAttributesLinksItems) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


