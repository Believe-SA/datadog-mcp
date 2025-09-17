# RUMApplicationList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RUMApplicationListAttributes**](RUMApplicationListAttributes.md) |  | 
**Id** | Pointer to **string** | RUM application ID. | [optional] 
**Type** | [**RUMApplicationListType**](RUMApplicationListType.md) |  | [default to RUM_APPLICATION]

## Methods

### NewRUMApplicationList

`func NewRUMApplicationList(attributes RUMApplicationListAttributes, type_ RUMApplicationListType, ) *RUMApplicationList`

NewRUMApplicationList instantiates a new RUMApplicationList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationListWithDefaults

`func NewRUMApplicationListWithDefaults() *RUMApplicationList`

NewRUMApplicationListWithDefaults instantiates a new RUMApplicationList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RUMApplicationList) GetAttributes() RUMApplicationListAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RUMApplicationList) GetAttributesOk() (*RUMApplicationListAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RUMApplicationList) SetAttributes(v RUMApplicationListAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RUMApplicationList) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RUMApplicationList) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RUMApplicationList) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RUMApplicationList) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RUMApplicationList) GetType() RUMApplicationListType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplicationList) GetTypeOk() (*RUMApplicationListType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplicationList) SetType(v RUMApplicationListType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


