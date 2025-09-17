# RetentionFilterCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | **bool** | Enable/Disable the retention filter. | 
**Filter** | [**SpansFilterCreate**](SpansFilterCreate.md) |  | 
**FilterType** | [**RetentionFilterType**](RetentionFilterType.md) |  | [default to SPANS_SAMPLING_PROCESSOR]
**Name** | **string** | The name of the retention filter. | 
**Rate** | **float64** | Sample rate to apply to spans going through this retention filter. A value of 1.0 keeps all spans matching the query. | 
**TraceRate** | Pointer to **float64** | Sample rate to apply to traces containing spans going through this retention filter. A value of 1.0 keeps all traces with spans matching the query. | [optional] 

## Methods

### NewRetentionFilterCreateAttributes

`func NewRetentionFilterCreateAttributes(enabled bool, filter SpansFilterCreate, filterType RetentionFilterType, name string, rate float64, ) *RetentionFilterCreateAttributes`

NewRetentionFilterCreateAttributes instantiates a new RetentionFilterCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterCreateAttributesWithDefaults

`func NewRetentionFilterCreateAttributesWithDefaults() *RetentionFilterCreateAttributes`

NewRetentionFilterCreateAttributesWithDefaults instantiates a new RetentionFilterCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *RetentionFilterCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RetentionFilterCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RetentionFilterCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetFilter

`func (o *RetentionFilterCreateAttributes) GetFilter() SpansFilterCreate`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RetentionFilterCreateAttributes) GetFilterOk() (*SpansFilterCreate, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RetentionFilterCreateAttributes) SetFilter(v SpansFilterCreate)`

SetFilter sets Filter field to given value.


### GetFilterType

`func (o *RetentionFilterCreateAttributes) GetFilterType() RetentionFilterType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *RetentionFilterCreateAttributes) GetFilterTypeOk() (*RetentionFilterType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *RetentionFilterCreateAttributes) SetFilterType(v RetentionFilterType)`

SetFilterType sets FilterType field to given value.


### GetName

`func (o *RetentionFilterCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RetentionFilterCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RetentionFilterCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRate

`func (o *RetentionFilterCreateAttributes) GetRate() float64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *RetentionFilterCreateAttributes) GetRateOk() (*float64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *RetentionFilterCreateAttributes) SetRate(v float64)`

SetRate sets Rate field to given value.


### GetTraceRate

`func (o *RetentionFilterCreateAttributes) GetTraceRate() float64`

GetTraceRate returns the TraceRate field if non-nil, zero value otherwise.

### GetTraceRateOk

`func (o *RetentionFilterCreateAttributes) GetTraceRateOk() (*float64, bool)`

GetTraceRateOk returns a tuple with the TraceRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceRate

`func (o *RetentionFilterCreateAttributes) SetTraceRate(v float64)`

SetTraceRate sets TraceRate field to given value.

### HasTraceRate

`func (o *RetentionFilterCreateAttributes) HasTraceRate() bool`

HasTraceRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


