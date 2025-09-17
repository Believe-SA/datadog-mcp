# DatasetResponseMulti

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DatasetResponse**](DatasetResponse.md) | The list of datasets returned in response. | [optional] 

## Methods

### NewDatasetResponseMulti

`func NewDatasetResponseMulti() *DatasetResponseMulti`

NewDatasetResponseMulti instantiates a new DatasetResponseMulti object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatasetResponseMultiWithDefaults

`func NewDatasetResponseMultiWithDefaults() *DatasetResponseMulti`

NewDatasetResponseMultiWithDefaults instantiates a new DatasetResponseMulti object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DatasetResponseMulti) GetData() []DatasetResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DatasetResponseMulti) GetDataOk() (*[]DatasetResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DatasetResponseMulti) SetData(v []DatasetResponse)`

SetData sets Data field to given value.

### HasData

`func (o *DatasetResponseMulti) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


