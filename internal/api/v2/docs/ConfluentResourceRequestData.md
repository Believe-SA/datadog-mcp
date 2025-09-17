# ConfluentResourceRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ConfluentResourceRequestAttributes**](ConfluentResourceRequestAttributes.md) |  | 
**Id** | **string** | The ID associated with a Confluent resource. | 
**Type** | [**ConfluentResourceType**](ConfluentResourceType.md) |  | [default to CONFLUENT_CLOUD_RESOURCES]

## Methods

### NewConfluentResourceRequestData

`func NewConfluentResourceRequestData(attributes ConfluentResourceRequestAttributes, id string, type_ ConfluentResourceType, ) *ConfluentResourceRequestData`

NewConfluentResourceRequestData instantiates a new ConfluentResourceRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentResourceRequestDataWithDefaults

`func NewConfluentResourceRequestDataWithDefaults() *ConfluentResourceRequestData`

NewConfluentResourceRequestDataWithDefaults instantiates a new ConfluentResourceRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ConfluentResourceRequestData) GetAttributes() ConfluentResourceRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ConfluentResourceRequestData) GetAttributesOk() (*ConfluentResourceRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ConfluentResourceRequestData) SetAttributes(v ConfluentResourceRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ConfluentResourceRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConfluentResourceRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConfluentResourceRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ConfluentResourceRequestData) GetType() ConfluentResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfluentResourceRequestData) GetTypeOk() (*ConfluentResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfluentResourceRequestData) SetType(v ConfluentResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


