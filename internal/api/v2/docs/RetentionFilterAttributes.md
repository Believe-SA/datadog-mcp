# RetentionFilterAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **int64** | The creation timestamp of the retention filter. | [optional] 
**CreatedBy** | Pointer to **string** | The creator of the retention filter. | [optional] 
**Editable** | Pointer to **bool** | Shows whether the filter can be edited. | [optional] 
**Enabled** | Pointer to **bool** | The status of the retention filter (Enabled/Disabled). | [optional] 
**ExecutionOrder** | Pointer to **int64** | The execution order of the retention filter. | [optional] 
**Filter** | Pointer to [**SpansFilter**](SpansFilter.md) |  | [optional] 
**FilterType** | Pointer to [**RetentionFilterType**](RetentionFilterType.md) |  | [optional] [default to SPANS_SAMPLING_PROCESSOR]
**ModifiedAt** | Pointer to **int64** | The modification timestamp of the retention filter. | [optional] 
**ModifiedBy** | Pointer to **string** | The modifier of the retention filter. | [optional] 
**Name** | Pointer to **string** | The name of the retention filter. | [optional] 
**Rate** | Pointer to **float64** | Sample rate to apply to spans going through this retention filter. A value of 1.0 keeps all spans matching the query. | [optional] 
**TraceRate** | Pointer to **float64** | Sample rate to apply to traces containing spans going through this retention filter. A value of 1.0 keeps all traces with spans matching the query. | [optional] 

## Methods

### NewRetentionFilterAttributes

`func NewRetentionFilterAttributes() *RetentionFilterAttributes`

NewRetentionFilterAttributes instantiates a new RetentionFilterAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterAttributesWithDefaults

`func NewRetentionFilterAttributesWithDefaults() *RetentionFilterAttributes`

NewRetentionFilterAttributesWithDefaults instantiates a new RetentionFilterAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *RetentionFilterAttributes) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RetentionFilterAttributes) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RetentionFilterAttributes) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RetentionFilterAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *RetentionFilterAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *RetentionFilterAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *RetentionFilterAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *RetentionFilterAttributes) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetEditable

`func (o *RetentionFilterAttributes) GetEditable() bool`

GetEditable returns the Editable field if non-nil, zero value otherwise.

### GetEditableOk

`func (o *RetentionFilterAttributes) GetEditableOk() (*bool, bool)`

GetEditableOk returns a tuple with the Editable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditable

`func (o *RetentionFilterAttributes) SetEditable(v bool)`

SetEditable sets Editable field to given value.

### HasEditable

`func (o *RetentionFilterAttributes) HasEditable() bool`

HasEditable returns a boolean if a field has been set.

### GetEnabled

`func (o *RetentionFilterAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RetentionFilterAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RetentionFilterAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *RetentionFilterAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExecutionOrder

`func (o *RetentionFilterAttributes) GetExecutionOrder() int64`

GetExecutionOrder returns the ExecutionOrder field if non-nil, zero value otherwise.

### GetExecutionOrderOk

`func (o *RetentionFilterAttributes) GetExecutionOrderOk() (*int64, bool)`

GetExecutionOrderOk returns a tuple with the ExecutionOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExecutionOrder

`func (o *RetentionFilterAttributes) SetExecutionOrder(v int64)`

SetExecutionOrder sets ExecutionOrder field to given value.

### HasExecutionOrder

`func (o *RetentionFilterAttributes) HasExecutionOrder() bool`

HasExecutionOrder returns a boolean if a field has been set.

### GetFilter

`func (o *RetentionFilterAttributes) GetFilter() SpansFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RetentionFilterAttributes) GetFilterOk() (*SpansFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RetentionFilterAttributes) SetFilter(v SpansFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RetentionFilterAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetFilterType

`func (o *RetentionFilterAttributes) GetFilterType() RetentionFilterType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *RetentionFilterAttributes) GetFilterTypeOk() (*RetentionFilterType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *RetentionFilterAttributes) SetFilterType(v RetentionFilterType)`

SetFilterType sets FilterType field to given value.

### HasFilterType

`func (o *RetentionFilterAttributes) HasFilterType() bool`

HasFilterType returns a boolean if a field has been set.

### GetModifiedAt

`func (o *RetentionFilterAttributes) GetModifiedAt() int64`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *RetentionFilterAttributes) GetModifiedAtOk() (*int64, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *RetentionFilterAttributes) SetModifiedAt(v int64)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *RetentionFilterAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetModifiedBy

`func (o *RetentionFilterAttributes) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *RetentionFilterAttributes) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *RetentionFilterAttributes) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *RetentionFilterAttributes) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetName

`func (o *RetentionFilterAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RetentionFilterAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RetentionFilterAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RetentionFilterAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRate

`func (o *RetentionFilterAttributes) GetRate() float64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *RetentionFilterAttributes) GetRateOk() (*float64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *RetentionFilterAttributes) SetRate(v float64)`

SetRate sets Rate field to given value.

### HasRate

`func (o *RetentionFilterAttributes) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetTraceRate

`func (o *RetentionFilterAttributes) GetTraceRate() float64`

GetTraceRate returns the TraceRate field if non-nil, zero value otherwise.

### GetTraceRateOk

`func (o *RetentionFilterAttributes) GetTraceRateOk() (*float64, bool)`

GetTraceRateOk returns a tuple with the TraceRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceRate

`func (o *RetentionFilterAttributes) SetTraceRate(v float64)`

SetTraceRate sets TraceRate field to given value.

### HasTraceRate

`func (o *RetentionFilterAttributes) HasTraceRate() bool`

HasTraceRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


