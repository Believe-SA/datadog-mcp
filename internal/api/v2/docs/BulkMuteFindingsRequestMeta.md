# BulkMuteFindingsRequestMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Findings** | Pointer to [**[]BulkMuteFindingsRequestMetaFindings**](BulkMuteFindingsRequestMetaFindings.md) | Array of findings. | [optional] 

## Methods

### NewBulkMuteFindingsRequestMeta

`func NewBulkMuteFindingsRequestMeta() *BulkMuteFindingsRequestMeta`

NewBulkMuteFindingsRequestMeta instantiates a new BulkMuteFindingsRequestMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkMuteFindingsRequestMetaWithDefaults

`func NewBulkMuteFindingsRequestMetaWithDefaults() *BulkMuteFindingsRequestMeta`

NewBulkMuteFindingsRequestMetaWithDefaults instantiates a new BulkMuteFindingsRequestMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFindings

`func (o *BulkMuteFindingsRequestMeta) GetFindings() []BulkMuteFindingsRequestMetaFindings`

GetFindings returns the Findings field if non-nil, zero value otherwise.

### GetFindingsOk

`func (o *BulkMuteFindingsRequestMeta) GetFindingsOk() (*[]BulkMuteFindingsRequestMetaFindings, bool)`

GetFindingsOk returns a tuple with the Findings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFindings

`func (o *BulkMuteFindingsRequestMeta) SetFindings(v []BulkMuteFindingsRequestMetaFindings)`

SetFindings sets Findings field to given value.

### HasFindings

`func (o *BulkMuteFindingsRequestMeta) HasFindings() bool`

HasFindings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


