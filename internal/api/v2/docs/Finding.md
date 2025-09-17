# Finding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**FindingAttributes**](FindingAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for this finding. | [optional] 
**Type** | Pointer to [**FindingType**](FindingType.md) |  | [optional] [default to FINDING]

## Methods

### NewFinding

`func NewFinding() *Finding`

NewFinding instantiates a new Finding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFindingWithDefaults

`func NewFindingWithDefaults() *Finding`

NewFindingWithDefaults instantiates a new Finding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Finding) GetAttributes() FindingAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Finding) GetAttributesOk() (*FindingAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Finding) SetAttributes(v FindingAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Finding) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Finding) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Finding) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Finding) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Finding) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *Finding) GetType() FindingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Finding) GetTypeOk() (*FindingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Finding) SetType(v FindingType)`

SetType sets Type field to given value.

### HasType

`func (o *Finding) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


