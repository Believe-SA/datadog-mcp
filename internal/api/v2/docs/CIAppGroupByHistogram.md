# CIAppGroupByHistogram

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | **float64** | The bin size of the histogram buckets. | 
**Max** | **float64** | The maximum value for the measure used in the histogram (values greater than this one are filtered out). | 
**Min** | **float64** | The minimum value for the measure used in the histogram (values smaller than this one are filtered out). | 

## Methods

### NewCIAppGroupByHistogram

`func NewCIAppGroupByHistogram(interval float64, max float64, min float64, ) *CIAppGroupByHistogram`

NewCIAppGroupByHistogram instantiates a new CIAppGroupByHistogram object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppGroupByHistogramWithDefaults

`func NewCIAppGroupByHistogramWithDefaults() *CIAppGroupByHistogram`

NewCIAppGroupByHistogramWithDefaults instantiates a new CIAppGroupByHistogram object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *CIAppGroupByHistogram) GetInterval() float64`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *CIAppGroupByHistogram) GetIntervalOk() (*float64, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *CIAppGroupByHistogram) SetInterval(v float64)`

SetInterval sets Interval field to given value.


### GetMax

`func (o *CIAppGroupByHistogram) GetMax() float64`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *CIAppGroupByHistogram) GetMaxOk() (*float64, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *CIAppGroupByHistogram) SetMax(v float64)`

SetMax sets Max field to given value.


### GetMin

`func (o *CIAppGroupByHistogram) GetMin() float64`

GetMin returns the Min field if non-nil, zero value otherwise.

### GetMinOk

`func (o *CIAppGroupByHistogram) GetMinOk() (*float64, bool)`

GetMinOk returns a tuple with the Min field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMin

`func (o *CIAppGroupByHistogram) SetMin(v float64)`

SetMin sets Min field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


