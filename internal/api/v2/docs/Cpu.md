# Cpu

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Max** | Pointer to **int64** | Maximum CPU usage observed for the job, expressed in millicores. This represents the upper bound of usage. | [optional] 
**P75** | Pointer to **int64** | 75th percentile of CPU usage (millicores). Represents a cost-saving configuration while covering most workloads. | [optional] 
**P95** | Pointer to **int64** | 95th percentile of CPU usage (millicores). Balances performance and cost, providing a safer margin than p75. | [optional] 

## Methods

### NewCpu

`func NewCpu() *Cpu`

NewCpu instantiates a new Cpu object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpuWithDefaults

`func NewCpuWithDefaults() *Cpu`

NewCpuWithDefaults instantiates a new Cpu object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMax

`func (o *Cpu) GetMax() int64`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *Cpu) GetMaxOk() (*int64, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *Cpu) SetMax(v int64)`

SetMax sets Max field to given value.

### HasMax

`func (o *Cpu) HasMax() bool`

HasMax returns a boolean if a field has been set.

### GetP75

`func (o *Cpu) GetP75() int64`

GetP75 returns the P75 field if non-nil, zero value otherwise.

### GetP75Ok

`func (o *Cpu) GetP75Ok() (*int64, bool)`

GetP75Ok returns a tuple with the P75 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP75

`func (o *Cpu) SetP75(v int64)`

SetP75 sets P75 field to given value.

### HasP75

`func (o *Cpu) HasP75() bool`

HasP75 returns a boolean if a field has been set.

### GetP95

`func (o *Cpu) GetP95() int64`

GetP95 returns the P95 field if non-nil, zero value otherwise.

### GetP95Ok

`func (o *Cpu) GetP95Ok() (*int64, bool)`

GetP95Ok returns a tuple with the P95 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP95

`func (o *Cpu) SetP95(v int64)`

SetP95 sets P95 field to given value.

### HasP95

`func (o *Cpu) HasP95() bool`

HasP95 returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


