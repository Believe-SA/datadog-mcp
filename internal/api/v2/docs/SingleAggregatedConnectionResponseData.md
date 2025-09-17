# SingleAggregatedConnectionResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SingleAggregatedConnectionResponseDataAttributes**](SingleAggregatedConnectionResponseDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | A unique identifier for the aggregated connection based on the group by values. | [optional] 
**Type** | Pointer to [**SingleAggregatedConnectionResponseDataType**](SingleAggregatedConnectionResponseDataType.md) |  | [optional] [default to AGGREGATED_CONNECTION]

## Methods

### NewSingleAggregatedConnectionResponseData

`func NewSingleAggregatedConnectionResponseData() *SingleAggregatedConnectionResponseData`

NewSingleAggregatedConnectionResponseData instantiates a new SingleAggregatedConnectionResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSingleAggregatedConnectionResponseDataWithDefaults

`func NewSingleAggregatedConnectionResponseDataWithDefaults() *SingleAggregatedConnectionResponseData`

NewSingleAggregatedConnectionResponseDataWithDefaults instantiates a new SingleAggregatedConnectionResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SingleAggregatedConnectionResponseData) GetAttributes() SingleAggregatedConnectionResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SingleAggregatedConnectionResponseData) GetAttributesOk() (*SingleAggregatedConnectionResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SingleAggregatedConnectionResponseData) SetAttributes(v SingleAggregatedConnectionResponseDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SingleAggregatedConnectionResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SingleAggregatedConnectionResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SingleAggregatedConnectionResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SingleAggregatedConnectionResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SingleAggregatedConnectionResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SingleAggregatedConnectionResponseData) GetType() SingleAggregatedConnectionResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SingleAggregatedConnectionResponseData) GetTypeOk() (*SingleAggregatedConnectionResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SingleAggregatedConnectionResponseData) SetType(v SingleAggregatedConnectionResponseDataType)`

SetType sets Type field to given value.

### HasType

`func (o *SingleAggregatedConnectionResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


