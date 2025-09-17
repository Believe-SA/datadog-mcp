# ListFindingsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Finding**](Finding.md) | Array of findings. | 
**Meta** | [**ListFindingsMeta**](ListFindingsMeta.md) |  | 

## Methods

### NewListFindingsResponse

`func NewListFindingsResponse(data []Finding, meta ListFindingsMeta, ) *ListFindingsResponse`

NewListFindingsResponse instantiates a new ListFindingsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListFindingsResponseWithDefaults

`func NewListFindingsResponseWithDefaults() *ListFindingsResponse`

NewListFindingsResponseWithDefaults instantiates a new ListFindingsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListFindingsResponse) GetData() []Finding`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListFindingsResponse) GetDataOk() (*[]Finding, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListFindingsResponse) SetData(v []Finding)`

SetData sets Data field to given value.


### GetMeta

`func (o *ListFindingsResponse) GetMeta() ListFindingsMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListFindingsResponse) GetMetaOk() (*ListFindingsMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListFindingsResponse) SetMeta(v ListFindingsMeta)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


