# DetailedFinding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DetailedFindingAttributes**](DetailedFindingAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for this finding. | [optional] 
**Type** | Pointer to [**DetailedFindingType**](DetailedFindingType.md) |  | [optional] [default to DETAILED_FINDING]

## Methods

### NewDetailedFinding

`func NewDetailedFinding() *DetailedFinding`

NewDetailedFinding instantiates a new DetailedFinding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDetailedFindingWithDefaults

`func NewDetailedFindingWithDefaults() *DetailedFinding`

NewDetailedFindingWithDefaults instantiates a new DetailedFinding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DetailedFinding) GetAttributes() DetailedFindingAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DetailedFinding) GetAttributesOk() (*DetailedFindingAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DetailedFinding) SetAttributes(v DetailedFindingAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DetailedFinding) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DetailedFinding) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DetailedFinding) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DetailedFinding) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DetailedFinding) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DetailedFinding) GetType() DetailedFindingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DetailedFinding) GetTypeOk() (*DetailedFindingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DetailedFinding) SetType(v DetailedFindingType)`

SetType sets Type field to given value.

### HasType

`func (o *DetailedFinding) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


