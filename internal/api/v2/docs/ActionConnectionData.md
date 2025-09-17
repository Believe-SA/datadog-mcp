# ActionConnectionData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ActionConnectionAttributes**](ActionConnectionAttributes.md) |  | 
**Id** | Pointer to **string** | The connection identifier | [optional] [readonly] 
**Type** | [**ActionConnectionDataType**](ActionConnectionDataType.md) |  | 

## Methods

### NewActionConnectionData

`func NewActionConnectionData(attributes ActionConnectionAttributes, type_ ActionConnectionDataType, ) *ActionConnectionData`

NewActionConnectionData instantiates a new ActionConnectionData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionConnectionDataWithDefaults

`func NewActionConnectionDataWithDefaults() *ActionConnectionData`

NewActionConnectionDataWithDefaults instantiates a new ActionConnectionData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ActionConnectionData) GetAttributes() ActionConnectionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ActionConnectionData) GetAttributesOk() (*ActionConnectionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ActionConnectionData) SetAttributes(v ActionConnectionAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ActionConnectionData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionConnectionData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionConnectionData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ActionConnectionData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ActionConnectionData) GetType() ActionConnectionDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActionConnectionData) GetTypeOk() (*ActionConnectionDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActionConnectionData) SetType(v ActionConnectionDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


