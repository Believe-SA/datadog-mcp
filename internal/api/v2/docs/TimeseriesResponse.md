# TimeseriesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**TimeseriesResponseAttributes**](TimeseriesResponseAttributes.md) |  | [optional] 
**Type** | Pointer to [**TimeseriesFormulaResponseType**](TimeseriesFormulaResponseType.md) |  | [optional] [default to TIMESERIES_RESPONSE]

## Methods

### NewTimeseriesResponse

`func NewTimeseriesResponse() *TimeseriesResponse`

NewTimeseriesResponse instantiates a new TimeseriesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesResponseWithDefaults

`func NewTimeseriesResponseWithDefaults() *TimeseriesResponse`

NewTimeseriesResponseWithDefaults instantiates a new TimeseriesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TimeseriesResponse) GetAttributes() TimeseriesResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TimeseriesResponse) GetAttributesOk() (*TimeseriesResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TimeseriesResponse) SetAttributes(v TimeseriesResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TimeseriesResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *TimeseriesResponse) GetType() TimeseriesFormulaResponseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TimeseriesResponse) GetTypeOk() (*TimeseriesFormulaResponseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TimeseriesResponse) SetType(v TimeseriesFormulaResponseType)`

SetType sets Type field to given value.

### HasType

`func (o *TimeseriesResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


