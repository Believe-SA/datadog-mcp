# TimeseriesFormulaRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TimeseriesFormulaRequestAttributes**](TimeseriesFormulaRequestAttributes.md) |  | 
**Type** | [**TimeseriesFormulaRequestType**](TimeseriesFormulaRequestType.md) |  | [default to TIMESERIES_REQUEST]

## Methods

### NewTimeseriesFormulaRequest

`func NewTimeseriesFormulaRequest(attributes TimeseriesFormulaRequestAttributes, type_ TimeseriesFormulaRequestType, ) *TimeseriesFormulaRequest`

NewTimeseriesFormulaRequest instantiates a new TimeseriesFormulaRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesFormulaRequestWithDefaults

`func NewTimeseriesFormulaRequestWithDefaults() *TimeseriesFormulaRequest`

NewTimeseriesFormulaRequestWithDefaults instantiates a new TimeseriesFormulaRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TimeseriesFormulaRequest) GetAttributes() TimeseriesFormulaRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TimeseriesFormulaRequest) GetAttributesOk() (*TimeseriesFormulaRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TimeseriesFormulaRequest) SetAttributes(v TimeseriesFormulaRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *TimeseriesFormulaRequest) GetType() TimeseriesFormulaRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TimeseriesFormulaRequest) GetTypeOk() (*TimeseriesFormulaRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TimeseriesFormulaRequest) SetType(v TimeseriesFormulaRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


