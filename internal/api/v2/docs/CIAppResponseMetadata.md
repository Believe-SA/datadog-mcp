# CIAppResponseMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Elapsed** | Pointer to **int64** | The time elapsed in milliseconds. | [optional] 
**RequestId** | Pointer to **string** | The identifier of the request. | [optional] 
**Status** | Pointer to [**CIAppResponseStatus**](CIAppResponseStatus.md) |  | [optional] 
**Warnings** | Pointer to [**[]CIAppWarning**](CIAppWarning.md) | A list of warnings (non-fatal errors) encountered. Partial results may return if warnings are present in the response. | [optional] 

## Methods

### NewCIAppResponseMetadata

`func NewCIAppResponseMetadata() *CIAppResponseMetadata`

NewCIAppResponseMetadata instantiates a new CIAppResponseMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppResponseMetadataWithDefaults

`func NewCIAppResponseMetadataWithDefaults() *CIAppResponseMetadata`

NewCIAppResponseMetadataWithDefaults instantiates a new CIAppResponseMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetElapsed

`func (o *CIAppResponseMetadata) GetElapsed() int64`

GetElapsed returns the Elapsed field if non-nil, zero value otherwise.

### GetElapsedOk

`func (o *CIAppResponseMetadata) GetElapsedOk() (*int64, bool)`

GetElapsedOk returns a tuple with the Elapsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsed

`func (o *CIAppResponseMetadata) SetElapsed(v int64)`

SetElapsed sets Elapsed field to given value.

### HasElapsed

`func (o *CIAppResponseMetadata) HasElapsed() bool`

HasElapsed returns a boolean if a field has been set.

### GetRequestId

`func (o *CIAppResponseMetadata) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *CIAppResponseMetadata) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *CIAppResponseMetadata) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *CIAppResponseMetadata) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetStatus

`func (o *CIAppResponseMetadata) GetStatus() CIAppResponseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppResponseMetadata) GetStatusOk() (*CIAppResponseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppResponseMetadata) SetStatus(v CIAppResponseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CIAppResponseMetadata) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWarnings

`func (o *CIAppResponseMetadata) GetWarnings() []CIAppWarning`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *CIAppResponseMetadata) GetWarningsOk() (*[]CIAppWarning, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *CIAppResponseMetadata) SetWarnings(v []CIAppWarning)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *CIAppResponseMetadata) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


