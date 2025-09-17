# BulkMuteFindingsResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | UUID used to identify the request | [optional] 
**Type** | Pointer to [**FindingType**](FindingType.md) |  | [optional] [default to FINDING]

## Methods

### NewBulkMuteFindingsResponseData

`func NewBulkMuteFindingsResponseData() *BulkMuteFindingsResponseData`

NewBulkMuteFindingsResponseData instantiates a new BulkMuteFindingsResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkMuteFindingsResponseDataWithDefaults

`func NewBulkMuteFindingsResponseDataWithDefaults() *BulkMuteFindingsResponseData`

NewBulkMuteFindingsResponseDataWithDefaults instantiates a new BulkMuteFindingsResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *BulkMuteFindingsResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BulkMuteFindingsResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BulkMuteFindingsResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *BulkMuteFindingsResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *BulkMuteFindingsResponseData) GetType() FindingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BulkMuteFindingsResponseData) GetTypeOk() (*FindingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BulkMuteFindingsResponseData) SetType(v FindingType)`

SetType sets Type field to given value.

### HasType

`func (o *BulkMuteFindingsResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


