# Layer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**LayerAttributes**](LayerAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | A unique identifier for this layer. | [optional] 
**Relationships** | Pointer to [**LayerRelationships**](LayerRelationships.md) |  | [optional] 
**Type** | [**LayerType**](LayerType.md) |  | [default to LAYERS]

## Methods

### NewLayer

`func NewLayer(type_ LayerType, ) *Layer`

NewLayer instantiates a new Layer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLayerWithDefaults

`func NewLayerWithDefaults() *Layer`

NewLayerWithDefaults instantiates a new Layer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Layer) GetAttributes() LayerAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Layer) GetAttributesOk() (*LayerAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Layer) SetAttributes(v LayerAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Layer) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Layer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Layer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Layer) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Layer) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *Layer) GetRelationships() LayerRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *Layer) GetRelationshipsOk() (*LayerRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *Layer) SetRelationships(v LayerRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *Layer) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *Layer) GetType() LayerType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Layer) GetTypeOk() (*LayerType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Layer) SetType(v LayerType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


