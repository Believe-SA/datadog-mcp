# ListTagsResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ListTagsResponseDataAttributes**](ListTagsResponseDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The device ID | [optional] 
**Type** | Pointer to **string** | The type of the resource. The value should always be tags. | [optional] 

## Methods

### NewListTagsResponseData

`func NewListTagsResponseData() *ListTagsResponseData`

NewListTagsResponseData instantiates a new ListTagsResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListTagsResponseDataWithDefaults

`func NewListTagsResponseDataWithDefaults() *ListTagsResponseData`

NewListTagsResponseDataWithDefaults instantiates a new ListTagsResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ListTagsResponseData) GetAttributes() ListTagsResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ListTagsResponseData) GetAttributesOk() (*ListTagsResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ListTagsResponseData) SetAttributes(v ListTagsResponseDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ListTagsResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ListTagsResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListTagsResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListTagsResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ListTagsResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ListTagsResponseData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListTagsResponseData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListTagsResponseData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ListTagsResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


