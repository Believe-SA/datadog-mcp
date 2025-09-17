# SingleAggregatedDnsResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SingleAggregatedDnsResponseDataAttributes**](SingleAggregatedDnsResponseDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | A unique identifier for the aggregated DNS traffic based on the group by values. | [optional] 
**Type** | Pointer to [**SingleAggregatedDnsResponseDataType**](SingleAggregatedDnsResponseDataType.md) |  | [optional] [default to AGGREGATED_DNS]

## Methods

### NewSingleAggregatedDnsResponseData

`func NewSingleAggregatedDnsResponseData() *SingleAggregatedDnsResponseData`

NewSingleAggregatedDnsResponseData instantiates a new SingleAggregatedDnsResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSingleAggregatedDnsResponseDataWithDefaults

`func NewSingleAggregatedDnsResponseDataWithDefaults() *SingleAggregatedDnsResponseData`

NewSingleAggregatedDnsResponseDataWithDefaults instantiates a new SingleAggregatedDnsResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SingleAggregatedDnsResponseData) GetAttributes() SingleAggregatedDnsResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SingleAggregatedDnsResponseData) GetAttributesOk() (*SingleAggregatedDnsResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SingleAggregatedDnsResponseData) SetAttributes(v SingleAggregatedDnsResponseDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SingleAggregatedDnsResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SingleAggregatedDnsResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SingleAggregatedDnsResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SingleAggregatedDnsResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SingleAggregatedDnsResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SingleAggregatedDnsResponseData) GetType() SingleAggregatedDnsResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SingleAggregatedDnsResponseData) GetTypeOk() (*SingleAggregatedDnsResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SingleAggregatedDnsResponseData) SetType(v SingleAggregatedDnsResponseDataType)`

SetType sets Type field to given value.

### HasType

`func (o *SingleAggregatedDnsResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


