# RUMApplicationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RUMApplicationUpdateAttributes**](RUMApplicationUpdateAttributes.md) |  | [optional] 
**Id** | **string** | RUM application ID. | 
**Type** | [**RUMApplicationUpdateType**](RUMApplicationUpdateType.md) |  | [default to RUM_APPLICATION_UPDATE]

## Methods

### NewRUMApplicationUpdate

`func NewRUMApplicationUpdate(id string, type_ RUMApplicationUpdateType, ) *RUMApplicationUpdate`

NewRUMApplicationUpdate instantiates a new RUMApplicationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationUpdateWithDefaults

`func NewRUMApplicationUpdateWithDefaults() *RUMApplicationUpdate`

NewRUMApplicationUpdateWithDefaults instantiates a new RUMApplicationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RUMApplicationUpdate) GetAttributes() RUMApplicationUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RUMApplicationUpdate) GetAttributesOk() (*RUMApplicationUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RUMApplicationUpdate) SetAttributes(v RUMApplicationUpdateAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *RUMApplicationUpdate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *RUMApplicationUpdate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RUMApplicationUpdate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RUMApplicationUpdate) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RUMApplicationUpdate) GetType() RUMApplicationUpdateType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplicationUpdate) GetTypeOk() (*RUMApplicationUpdateType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplicationUpdate) SetType(v RUMApplicationUpdateType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


