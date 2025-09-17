# CasesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]Case**](Case.md) | Cases response data | [optional] 
**Meta** | Pointer to [**CasesResponseMeta**](CasesResponseMeta.md) |  | [optional] 

## Methods

### NewCasesResponse

`func NewCasesResponse() *CasesResponse`

NewCasesResponse instantiates a new CasesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCasesResponseWithDefaults

`func NewCasesResponseWithDefaults() *CasesResponse`

NewCasesResponseWithDefaults instantiates a new CasesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CasesResponse) GetData() []Case`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CasesResponse) GetDataOk() (*[]Case, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CasesResponse) SetData(v []Case)`

SetData sets Data field to given value.

### HasData

`func (o *CasesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *CasesResponse) GetMeta() CasesResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CasesResponse) GetMetaOk() (*CasesResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CasesResponse) SetMeta(v CasesResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CasesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


