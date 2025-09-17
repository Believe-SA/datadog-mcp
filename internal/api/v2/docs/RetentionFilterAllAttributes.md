# RetentionFilterAllAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **int64** | The creation timestamp of the retention filter. | [optional] 
**CreatedBy** | Pointer to **string** | The creator of the retention filter. | [optional] 
**Editable** | Pointer to **bool** | Shows whether the filter can be edited. | [optional] 
**Enabled** | Pointer to **bool** | The status of the retention filter (Enabled/Disabled). | [optional] 
**ExecutionOrder** | Pointer to **int64** | The execution order of the retention filter. | [optional] 
**Filter** | Pointer to [**SpansFilter**](SpansFilter.md) |  | [optional] 
**FilterType** | Pointer to [**RetentionFilterAllType**](RetentionFilterAllType.md) |  | [optional] [default to SPANS_SAMPLING_PROCESSOR]
**ModifiedAt** | Pointer to **int64** | The modification timestamp of the retention filter. | [optional] 
**ModifiedBy** | Pointer to **string** | The modifier of the retention filter. | [optional] 
**Name** | Pointer to **string** | The name of the retention filter. | [optional] 
**Rate** | Pointer to **float64** | Sample rate to apply to spans going through this retention filter. A value of 1.0 keeps all spans matching the query. | [optional] 
**TraceRate** | Pointer to **float64** | Sample rate to apply to traces containing spans going through this retention filter. A value of 1.0 keeps all traces with spans matching the query. | [optional] 

## Methods

### NewRetentionFilterAllAttributes

`func NewRetentionFilterAllAttributes() *RetentionFilterAllAttributes`

NewRetentionFilterAllAttributes instantiates a new RetentionFilterAllAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterAllAttributesWithDefaults

`func NewRetentionFilterAllAttributesWithDefaults() *RetentionFilterAllAttributes`

NewRetentionFilterAllAttributesWithDefaults instantiates a new RetentionFilterAllAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *RetentionFilterAllAttributes) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RetentionFilterAllAttributes) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RetentionFilterAllAttributes) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RetentionFilterAllAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *RetentionFilterAllAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *RetentionFilterAllAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *RetentionFilterAllAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *RetentionFilterAllAttributes) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetEditable

`func (o *RetentionFilterAllAttributes) GetEditable() bool`

GetEditable returns the Editable field if non-nil, zero value otherwise.

### GetEditableOk

`func (o *RetentionFilterAllAttributes) GetEditableOk() (*bool, bool)`

GetEditableOk returns a tuple with the Editable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditable

`func (o *RetentionFilterAllAttributes) SetEditable(v bool)`

SetEditable sets Editable field to given value.

### HasEditable

`func (o *RetentionFilterAllAttributes) HasEditable() bool`

HasEditable returns a boolean if a field has been set.

### GetEnabled

`func (o *RetentionFilterAllAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RetentionFilterAllAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RetentionFilterAllAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *RetentionFilterAllAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExecutionOrder

`func (o *RetentionFilterAllAttributes) GetExecutionOrder() int64`

GetExecutionOrder returns the ExecutionOrder field if non-nil, zero value otherwise.

### GetExecutionOrderOk

`func (o *RetentionFilterAllAttributes) GetExecutionOrderOk() (*int64, bool)`

GetExecutionOrderOk returns a tuple with the ExecutionOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExecutionOrder

`func (o *RetentionFilterAllAttributes) SetExecutionOrder(v int64)`

SetExecutionOrder sets ExecutionOrder field to given value.

### HasExecutionOrder

`func (o *RetentionFilterAllAttributes) HasExecutionOrder() bool`

HasExecutionOrder returns a boolean if a field has been set.

### GetFilter

`func (o *RetentionFilterAllAttributes) GetFilter() SpansFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RetentionFilterAllAttributes) GetFilterOk() (*SpansFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RetentionFilterAllAttributes) SetFilter(v SpansFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RetentionFilterAllAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetFilterType

`func (o *RetentionFilterAllAttributes) GetFilterType() RetentionFilterAllType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *RetentionFilterAllAttributes) GetFilterTypeOk() (*RetentionFilterAllType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *RetentionFilterAllAttributes) SetFilterType(v RetentionFilterAllType)`

SetFilterType sets FilterType field to given value.

### HasFilterType

`func (o *RetentionFilterAllAttributes) HasFilterType() bool`

HasFilterType returns a boolean if a field has been set.

### GetModifiedAt

`func (o *RetentionFilterAllAttributes) GetModifiedAt() int64`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *RetentionFilterAllAttributes) GetModifiedAtOk() (*int64, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *RetentionFilterAllAttributes) SetModifiedAt(v int64)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *RetentionFilterAllAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetModifiedBy

`func (o *RetentionFilterAllAttributes) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *RetentionFilterAllAttributes) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *RetentionFilterAllAttributes) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *RetentionFilterAllAttributes) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetName

`func (o *RetentionFilterAllAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RetentionFilterAllAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RetentionFilterAllAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RetentionFilterAllAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRate

`func (o *RetentionFilterAllAttributes) GetRate() float64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *RetentionFilterAllAttributes) GetRateOk() (*float64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *RetentionFilterAllAttributes) SetRate(v float64)`

SetRate sets Rate field to given value.

### HasRate

`func (o *RetentionFilterAllAttributes) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetTraceRate

`func (o *RetentionFilterAllAttributes) GetTraceRate() float64`

GetTraceRate returns the TraceRate field if non-nil, zero value otherwise.

### GetTraceRateOk

`func (o *RetentionFilterAllAttributes) GetTraceRateOk() (*float64, bool)`

GetTraceRateOk returns a tuple with the TraceRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceRate

`func (o *RetentionFilterAllAttributes) SetTraceRate(v float64)`

SetTraceRate sets TraceRate field to given value.

### HasTraceRate

`func (o *RetentionFilterAllAttributes) HasTraceRate() bool`

HasTraceRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


