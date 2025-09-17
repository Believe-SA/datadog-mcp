# ListPipelinesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ObservabilityPipelineData**](ObservabilityPipelineData.md) | The &#x60;schema&#x60; &#x60;data&#x60;. | 
**Meta** | Pointer to [**ListPipelinesResponseMeta**](ListPipelinesResponseMeta.md) |  | [optional] 

## Methods

### NewListPipelinesResponse

`func NewListPipelinesResponse(data []ObservabilityPipelineData, ) *ListPipelinesResponse`

NewListPipelinesResponse instantiates a new ListPipelinesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListPipelinesResponseWithDefaults

`func NewListPipelinesResponseWithDefaults() *ListPipelinesResponse`

NewListPipelinesResponseWithDefaults instantiates a new ListPipelinesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListPipelinesResponse) GetData() []ObservabilityPipelineData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListPipelinesResponse) GetDataOk() (*[]ObservabilityPipelineData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListPipelinesResponse) SetData(v []ObservabilityPipelineData)`

SetData sets Data field to given value.


### GetMeta

`func (o *ListPipelinesResponse) GetMeta() ListPipelinesResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListPipelinesResponse) GetMetaOk() (*ListPipelinesResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListPipelinesResponse) SetMeta(v ListPipelinesResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListPipelinesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


