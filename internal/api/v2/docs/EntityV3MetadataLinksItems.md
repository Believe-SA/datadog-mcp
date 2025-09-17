# EntityV3MetadataLinksItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Link name. | 
**Provider** | Pointer to **string** | Link provider. | [optional] 
**Type** | **string** | Link type. | [default to "other"]
**Url** | **string** | Link URL. | 

## Methods

### NewEntityV3MetadataLinksItems

`func NewEntityV3MetadataLinksItems(name string, type_ string, url string, ) *EntityV3MetadataLinksItems`

NewEntityV3MetadataLinksItems instantiates a new EntityV3MetadataLinksItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3MetadataLinksItemsWithDefaults

`func NewEntityV3MetadataLinksItemsWithDefaults() *EntityV3MetadataLinksItems`

NewEntityV3MetadataLinksItemsWithDefaults instantiates a new EntityV3MetadataLinksItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EntityV3MetadataLinksItems) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EntityV3MetadataLinksItems) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EntityV3MetadataLinksItems) SetName(v string)`

SetName sets Name field to given value.


### GetProvider

`func (o *EntityV3MetadataLinksItems) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *EntityV3MetadataLinksItems) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *EntityV3MetadataLinksItems) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *EntityV3MetadataLinksItems) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetType

`func (o *EntityV3MetadataLinksItems) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityV3MetadataLinksItems) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityV3MetadataLinksItems) SetType(v string)`

SetType sets Type field to given value.


### GetUrl

`func (o *EntityV3MetadataLinksItems) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EntityV3MetadataLinksItems) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EntityV3MetadataLinksItems) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


