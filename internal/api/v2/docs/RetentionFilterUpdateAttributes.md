# RetentionFilterUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | **bool** | Enable/Disable the retention filter. | 
**Filter** | [**SpansFilterCreate**](SpansFilterCreate.md) |  | 
**FilterType** | [**RetentionFilterAllType**](RetentionFilterAllType.md) |  | [default to SPANS_SAMPLING_PROCESSOR]
**Name** | **string** | The name of the retention filter. | 
**Rate** | **float64** | Sample rate to apply to spans going through this retention filter. A value of 1.0 keeps all spans matching the query. | 
**TraceRate** | Pointer to **float64** | Sample rate to apply to traces containing spans going through this retention filter. A value of 1.0 keeps all traces with spans matching the query. | [optional] 

## Methods

### NewRetentionFilterUpdateAttributes

`func NewRetentionFilterUpdateAttributes(enabled bool, filter SpansFilterCreate, filterType RetentionFilterAllType, name string, rate float64, ) *RetentionFilterUpdateAttributes`

NewRetentionFilterUpdateAttributes instantiates a new RetentionFilterUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterUpdateAttributesWithDefaults

`func NewRetentionFilterUpdateAttributesWithDefaults() *RetentionFilterUpdateAttributes`

NewRetentionFilterUpdateAttributesWithDefaults instantiates a new RetentionFilterUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *RetentionFilterUpdateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RetentionFilterUpdateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RetentionFilterUpdateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetFilter

`func (o *RetentionFilterUpdateAttributes) GetFilter() SpansFilterCreate`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RetentionFilterUpdateAttributes) GetFilterOk() (*SpansFilterCreate, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RetentionFilterUpdateAttributes) SetFilter(v SpansFilterCreate)`

SetFilter sets Filter field to given value.


### GetFilterType

`func (o *RetentionFilterUpdateAttributes) GetFilterType() RetentionFilterAllType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *RetentionFilterUpdateAttributes) GetFilterTypeOk() (*RetentionFilterAllType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *RetentionFilterUpdateAttributes) SetFilterType(v RetentionFilterAllType)`

SetFilterType sets FilterType field to given value.


### GetName

`func (o *RetentionFilterUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RetentionFilterUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RetentionFilterUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRate

`func (o *RetentionFilterUpdateAttributes) GetRate() float64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *RetentionFilterUpdateAttributes) GetRateOk() (*float64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *RetentionFilterUpdateAttributes) SetRate(v float64)`

SetRate sets Rate field to given value.


### GetTraceRate

`func (o *RetentionFilterUpdateAttributes) GetTraceRate() float64`

GetTraceRate returns the TraceRate field if non-nil, zero value otherwise.

### GetTraceRateOk

`func (o *RetentionFilterUpdateAttributes) GetTraceRateOk() (*float64, bool)`

GetTraceRateOk returns a tuple with the TraceRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceRate

`func (o *RetentionFilterUpdateAttributes) SetTraceRate(v float64)`

SetTraceRate sets TraceRate field to given value.

### HasTraceRate

`func (o *RetentionFilterUpdateAttributes) HasTraceRate() bool`

HasTraceRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


