# CIAppResponseMetadataWithPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Elapsed** | Pointer to **int64** | The time elapsed in milliseconds. | [optional] 
**Page** | Pointer to [**CIAppResponsePage**](CIAppResponsePage.md) |  | [optional] 
**RequestId** | Pointer to **string** | The identifier of the request. | [optional] 
**Status** | Pointer to [**CIAppResponseStatus**](CIAppResponseStatus.md) |  | [optional] 
**Warnings** | Pointer to [**[]CIAppWarning**](CIAppWarning.md) | A list of warnings (non-fatal errors) encountered. Partial results may return if warnings are present in the response. | [optional] 

## Methods

### NewCIAppResponseMetadataWithPagination

`func NewCIAppResponseMetadataWithPagination() *CIAppResponseMetadataWithPagination`

NewCIAppResponseMetadataWithPagination instantiates a new CIAppResponseMetadataWithPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppResponseMetadataWithPaginationWithDefaults

`func NewCIAppResponseMetadataWithPaginationWithDefaults() *CIAppResponseMetadataWithPagination`

NewCIAppResponseMetadataWithPaginationWithDefaults instantiates a new CIAppResponseMetadataWithPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetElapsed

`func (o *CIAppResponseMetadataWithPagination) GetElapsed() int64`

GetElapsed returns the Elapsed field if non-nil, zero value otherwise.

### GetElapsedOk

`func (o *CIAppResponseMetadataWithPagination) GetElapsedOk() (*int64, bool)`

GetElapsedOk returns a tuple with the Elapsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsed

`func (o *CIAppResponseMetadataWithPagination) SetElapsed(v int64)`

SetElapsed sets Elapsed field to given value.

### HasElapsed

`func (o *CIAppResponseMetadataWithPagination) HasElapsed() bool`

HasElapsed returns a boolean if a field has been set.

### GetPage

`func (o *CIAppResponseMetadataWithPagination) GetPage() CIAppResponsePage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *CIAppResponseMetadataWithPagination) GetPageOk() (*CIAppResponsePage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *CIAppResponseMetadataWithPagination) SetPage(v CIAppResponsePage)`

SetPage sets Page field to given value.

### HasPage

`func (o *CIAppResponseMetadataWithPagination) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRequestId

`func (o *CIAppResponseMetadataWithPagination) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *CIAppResponseMetadataWithPagination) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *CIAppResponseMetadataWithPagination) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *CIAppResponseMetadataWithPagination) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetStatus

`func (o *CIAppResponseMetadataWithPagination) GetStatus() CIAppResponseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppResponseMetadataWithPagination) GetStatusOk() (*CIAppResponseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppResponseMetadataWithPagination) SetStatus(v CIAppResponseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CIAppResponseMetadataWithPagination) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWarnings

`func (o *CIAppResponseMetadataWithPagination) GetWarnings() []CIAppWarning`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *CIAppResponseMetadataWithPagination) GetWarningsOk() (*[]CIAppWarning, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *CIAppResponseMetadataWithPagination) SetWarnings(v []CIAppWarning)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *CIAppResponseMetadataWithPagination) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


