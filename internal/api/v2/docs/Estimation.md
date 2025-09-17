# Estimation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cpu** | Pointer to [**Cpu**](Cpu.md) |  | [optional] 
**EphemeralStorage** | Pointer to **int64** | Recommended ephemeral storage allocation (in MiB). Derived from job temporary storage patterns. | [optional] 
**Heap** | Pointer to **int64** | Recommended JVM heap size (in MiB). | [optional] 
**Memory** | Pointer to **int64** | Recommended total memory allocation (in MiB). Includes both heap and overhead. | [optional] 
**Overhead** | Pointer to **int64** | Recommended JVM overhead (in MiB). Computed as total memory - heap. | [optional] 

## Methods

### NewEstimation

`func NewEstimation() *Estimation`

NewEstimation instantiates a new Estimation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEstimationWithDefaults

`func NewEstimationWithDefaults() *Estimation`

NewEstimationWithDefaults instantiates a new Estimation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCpu

`func (o *Estimation) GetCpu() Cpu`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *Estimation) GetCpuOk() (*Cpu, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *Estimation) SetCpu(v Cpu)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *Estimation) HasCpu() bool`

HasCpu returns a boolean if a field has been set.

### GetEphemeralStorage

`func (o *Estimation) GetEphemeralStorage() int64`

GetEphemeralStorage returns the EphemeralStorage field if non-nil, zero value otherwise.

### GetEphemeralStorageOk

`func (o *Estimation) GetEphemeralStorageOk() (*int64, bool)`

GetEphemeralStorageOk returns a tuple with the EphemeralStorage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEphemeralStorage

`func (o *Estimation) SetEphemeralStorage(v int64)`

SetEphemeralStorage sets EphemeralStorage field to given value.

### HasEphemeralStorage

`func (o *Estimation) HasEphemeralStorage() bool`

HasEphemeralStorage returns a boolean if a field has been set.

### GetHeap

`func (o *Estimation) GetHeap() int64`

GetHeap returns the Heap field if non-nil, zero value otherwise.

### GetHeapOk

`func (o *Estimation) GetHeapOk() (*int64, bool)`

GetHeapOk returns a tuple with the Heap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeap

`func (o *Estimation) SetHeap(v int64)`

SetHeap sets Heap field to given value.

### HasHeap

`func (o *Estimation) HasHeap() bool`

HasHeap returns a boolean if a field has been set.

### GetMemory

`func (o *Estimation) GetMemory() int64`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *Estimation) GetMemoryOk() (*int64, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *Estimation) SetMemory(v int64)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *Estimation) HasMemory() bool`

HasMemory returns a boolean if a field has been set.

### GetOverhead

`func (o *Estimation) GetOverhead() int64`

GetOverhead returns the Overhead field if non-nil, zero value otherwise.

### GetOverheadOk

`func (o *Estimation) GetOverheadOk() (*int64, bool)`

GetOverheadOk returns a tuple with the Overhead field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverhead

`func (o *Estimation) SetOverhead(v int64)`

SetOverhead sets Overhead field to given value.

### HasOverhead

`func (o *Estimation) HasOverhead() bool`

HasOverhead returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


