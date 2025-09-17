# SpansMetricUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SpansMetricUpdateAttributes**](SpansMetricUpdateAttributes.md) |  | 
**Type** | [**SpansMetricType**](SpansMetricType.md) |  | [default to SPANS_METRICS]

## Methods

### NewSpansMetricUpdateData

`func NewSpansMetricUpdateData(attributes SpansMetricUpdateAttributes, type_ SpansMetricType, ) *SpansMetricUpdateData`

NewSpansMetricUpdateData instantiates a new SpansMetricUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricUpdateDataWithDefaults

`func NewSpansMetricUpdateDataWithDefaults() *SpansMetricUpdateData`

NewSpansMetricUpdateDataWithDefaults instantiates a new SpansMetricUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansMetricUpdateData) GetAttributes() SpansMetricUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansMetricUpdateData) GetAttributesOk() (*SpansMetricUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansMetricUpdateData) SetAttributes(v SpansMetricUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *SpansMetricUpdateData) GetType() SpansMetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansMetricUpdateData) GetTypeOk() (*SpansMetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansMetricUpdateData) SetType(v SpansMetricType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


