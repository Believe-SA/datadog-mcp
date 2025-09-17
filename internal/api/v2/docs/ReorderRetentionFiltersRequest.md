# ReorderRetentionFiltersRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]RetentionFilterWithoutAttributes**](RetentionFilterWithoutAttributes.md) | A list of retention filters objects. | 

## Methods

### NewReorderRetentionFiltersRequest

`func NewReorderRetentionFiltersRequest(data []RetentionFilterWithoutAttributes, ) *ReorderRetentionFiltersRequest`

NewReorderRetentionFiltersRequest instantiates a new ReorderRetentionFiltersRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReorderRetentionFiltersRequestWithDefaults

`func NewReorderRetentionFiltersRequestWithDefaults() *ReorderRetentionFiltersRequest`

NewReorderRetentionFiltersRequestWithDefaults instantiates a new ReorderRetentionFiltersRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ReorderRetentionFiltersRequest) GetData() []RetentionFilterWithoutAttributes`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ReorderRetentionFiltersRequest) GetDataOk() (*[]RetentionFilterWithoutAttributes, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ReorderRetentionFiltersRequest) SetData(v []RetentionFilterWithoutAttributes)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


