# RUMApplicationCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RUMApplicationCreateAttributes**](RUMApplicationCreateAttributes.md) |  | 
**Type** | [**RUMApplicationCreateType**](RUMApplicationCreateType.md) |  | [default to RUM_APPLICATION_CREATE]

## Methods

### NewRUMApplicationCreate

`func NewRUMApplicationCreate(attributes RUMApplicationCreateAttributes, type_ RUMApplicationCreateType, ) *RUMApplicationCreate`

NewRUMApplicationCreate instantiates a new RUMApplicationCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationCreateWithDefaults

`func NewRUMApplicationCreateWithDefaults() *RUMApplicationCreate`

NewRUMApplicationCreateWithDefaults instantiates a new RUMApplicationCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RUMApplicationCreate) GetAttributes() RUMApplicationCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RUMApplicationCreate) GetAttributesOk() (*RUMApplicationCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RUMApplicationCreate) SetAttributes(v RUMApplicationCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *RUMApplicationCreate) GetType() RUMApplicationCreateType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplicationCreate) GetTypeOk() (*RUMApplicationCreateType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplicationCreate) SetType(v RUMApplicationCreateType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


