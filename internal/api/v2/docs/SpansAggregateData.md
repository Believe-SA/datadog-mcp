# SpansAggregateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SpansAggregateRequestAttributes**](SpansAggregateRequestAttributes.md) |  | [optional] 
**Type** | Pointer to [**SpansAggregateRequestType**](SpansAggregateRequestType.md) |  | [optional] [default to AGGREGATE_REQUEST]

## Methods

### NewSpansAggregateData

`func NewSpansAggregateData() *SpansAggregateData`

NewSpansAggregateData instantiates a new SpansAggregateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateDataWithDefaults

`func NewSpansAggregateDataWithDefaults() *SpansAggregateData`

NewSpansAggregateDataWithDefaults instantiates a new SpansAggregateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansAggregateData) GetAttributes() SpansAggregateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansAggregateData) GetAttributesOk() (*SpansAggregateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansAggregateData) SetAttributes(v SpansAggregateRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SpansAggregateData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *SpansAggregateData) GetType() SpansAggregateRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansAggregateData) GetTypeOk() (*SpansAggregateRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansAggregateData) SetType(v SpansAggregateRequestType)`

SetType sets Type field to given value.

### HasType

`func (o *SpansAggregateData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


