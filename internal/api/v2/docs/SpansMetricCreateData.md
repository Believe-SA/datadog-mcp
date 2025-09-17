# SpansMetricCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SpansMetricCreateAttributes**](SpansMetricCreateAttributes.md) |  | 
**Id** | **string** | The name of the span-based metric. | 
**Type** | [**SpansMetricType**](SpansMetricType.md) |  | [default to SPANS_METRICS]

## Methods

### NewSpansMetricCreateData

`func NewSpansMetricCreateData(attributes SpansMetricCreateAttributes, id string, type_ SpansMetricType, ) *SpansMetricCreateData`

NewSpansMetricCreateData instantiates a new SpansMetricCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricCreateDataWithDefaults

`func NewSpansMetricCreateDataWithDefaults() *SpansMetricCreateData`

NewSpansMetricCreateDataWithDefaults instantiates a new SpansMetricCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansMetricCreateData) GetAttributes() SpansMetricCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansMetricCreateData) GetAttributesOk() (*SpansMetricCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansMetricCreateData) SetAttributes(v SpansMetricCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *SpansMetricCreateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SpansMetricCreateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SpansMetricCreateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *SpansMetricCreateData) GetType() SpansMetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansMetricCreateData) GetTypeOk() (*SpansMetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansMetricCreateData) SetType(v SpansMetricType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


