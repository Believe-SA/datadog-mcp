# ConfluentResourceResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ConfluentResourceResponseAttributes**](ConfluentResourceResponseAttributes.md) |  | 
**Id** | **string** | The ID associated with the Confluent resource. | 
**Type** | [**ConfluentResourceType**](ConfluentResourceType.md) |  | [default to CONFLUENT_CLOUD_RESOURCES]

## Methods

### NewConfluentResourceResponseData

`func NewConfluentResourceResponseData(attributes ConfluentResourceResponseAttributes, id string, type_ ConfluentResourceType, ) *ConfluentResourceResponseData`

NewConfluentResourceResponseData instantiates a new ConfluentResourceResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentResourceResponseDataWithDefaults

`func NewConfluentResourceResponseDataWithDefaults() *ConfluentResourceResponseData`

NewConfluentResourceResponseDataWithDefaults instantiates a new ConfluentResourceResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ConfluentResourceResponseData) GetAttributes() ConfluentResourceResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ConfluentResourceResponseData) GetAttributesOk() (*ConfluentResourceResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ConfluentResourceResponseData) SetAttributes(v ConfluentResourceResponseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ConfluentResourceResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConfluentResourceResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConfluentResourceResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ConfluentResourceResponseData) GetType() ConfluentResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfluentResourceResponseData) GetTypeOk() (*ConfluentResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfluentResourceResponseData) SetType(v ConfluentResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


