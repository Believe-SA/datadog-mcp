# LeakedKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**LeakedKeyAttributes**](LeakedKeyAttributes.md) |  | 
**Id** | **string** | The LeakedKey id. | 
**Type** | [**LeakedKeyType**](LeakedKeyType.md) |  | [default to LEAKED_KEYS]

## Methods

### NewLeakedKey

`func NewLeakedKey(attributes LeakedKeyAttributes, id string, type_ LeakedKeyType, ) *LeakedKey`

NewLeakedKey instantiates a new LeakedKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLeakedKeyWithDefaults

`func NewLeakedKeyWithDefaults() *LeakedKey`

NewLeakedKeyWithDefaults instantiates a new LeakedKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *LeakedKey) GetAttributes() LeakedKeyAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *LeakedKey) GetAttributesOk() (*LeakedKeyAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *LeakedKey) SetAttributes(v LeakedKeyAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *LeakedKey) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LeakedKey) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LeakedKey) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *LeakedKey) GetType() LeakedKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LeakedKey) GetTypeOk() (*LeakedKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LeakedKey) SetType(v LeakedKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


