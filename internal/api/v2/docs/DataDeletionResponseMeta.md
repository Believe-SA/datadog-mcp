# DataDeletionResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CountProduct** | Pointer to **map[string]int64** | The total deletion requests created by product. | [optional] 
**CountStatus** | Pointer to **map[string]int64** | The total deletion requests created by status. | [optional] 
**NextPage** | Pointer to **string** | The next page when searching deletion requests created in the current organization. | [optional] 
**Product** | Pointer to **string** | The product of the deletion request. | [optional] 
**RequestStatus** | Pointer to **string** | The status of the executed request. | [optional] 

## Methods

### NewDataDeletionResponseMeta

`func NewDataDeletionResponseMeta() *DataDeletionResponseMeta`

NewDataDeletionResponseMeta instantiates a new DataDeletionResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataDeletionResponseMetaWithDefaults

`func NewDataDeletionResponseMetaWithDefaults() *DataDeletionResponseMeta`

NewDataDeletionResponseMetaWithDefaults instantiates a new DataDeletionResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCountProduct

`func (o *DataDeletionResponseMeta) GetCountProduct() map[string]int64`

GetCountProduct returns the CountProduct field if non-nil, zero value otherwise.

### GetCountProductOk

`func (o *DataDeletionResponseMeta) GetCountProductOk() (*map[string]int64, bool)`

GetCountProductOk returns a tuple with the CountProduct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountProduct

`func (o *DataDeletionResponseMeta) SetCountProduct(v map[string]int64)`

SetCountProduct sets CountProduct field to given value.

### HasCountProduct

`func (o *DataDeletionResponseMeta) HasCountProduct() bool`

HasCountProduct returns a boolean if a field has been set.

### GetCountStatus

`func (o *DataDeletionResponseMeta) GetCountStatus() map[string]int64`

GetCountStatus returns the CountStatus field if non-nil, zero value otherwise.

### GetCountStatusOk

`func (o *DataDeletionResponseMeta) GetCountStatusOk() (*map[string]int64, bool)`

GetCountStatusOk returns a tuple with the CountStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountStatus

`func (o *DataDeletionResponseMeta) SetCountStatus(v map[string]int64)`

SetCountStatus sets CountStatus field to given value.

### HasCountStatus

`func (o *DataDeletionResponseMeta) HasCountStatus() bool`

HasCountStatus returns a boolean if a field has been set.

### GetNextPage

`func (o *DataDeletionResponseMeta) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *DataDeletionResponseMeta) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *DataDeletionResponseMeta) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.

### HasNextPage

`func (o *DataDeletionResponseMeta) HasNextPage() bool`

HasNextPage returns a boolean if a field has been set.

### GetProduct

`func (o *DataDeletionResponseMeta) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *DataDeletionResponseMeta) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *DataDeletionResponseMeta) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *DataDeletionResponseMeta) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetRequestStatus

`func (o *DataDeletionResponseMeta) GetRequestStatus() string`

GetRequestStatus returns the RequestStatus field if non-nil, zero value otherwise.

### GetRequestStatusOk

`func (o *DataDeletionResponseMeta) GetRequestStatusOk() (*string, bool)`

GetRequestStatusOk returns a tuple with the RequestStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestStatus

`func (o *DataDeletionResponseMeta) SetRequestStatus(v string)`

SetRequestStatus sets RequestStatus field to given value.

### HasRequestStatus

`func (o *DataDeletionResponseMeta) HasRequestStatus() bool`

HasRequestStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


