# BulkMuteFindingsRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**BulkMuteFindingsRequestAttributes**](BulkMuteFindingsRequestAttributes.md) |  | 
**Id** | **string** | UUID to identify the request | 
**Meta** | [**BulkMuteFindingsRequestMeta**](BulkMuteFindingsRequestMeta.md) |  | 
**Type** | [**FindingType**](FindingType.md) |  | [default to FINDING]

## Methods

### NewBulkMuteFindingsRequestData

`func NewBulkMuteFindingsRequestData(attributes BulkMuteFindingsRequestAttributes, id string, meta BulkMuteFindingsRequestMeta, type_ FindingType, ) *BulkMuteFindingsRequestData`

NewBulkMuteFindingsRequestData instantiates a new BulkMuteFindingsRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkMuteFindingsRequestDataWithDefaults

`func NewBulkMuteFindingsRequestDataWithDefaults() *BulkMuteFindingsRequestData`

NewBulkMuteFindingsRequestDataWithDefaults instantiates a new BulkMuteFindingsRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *BulkMuteFindingsRequestData) GetAttributes() BulkMuteFindingsRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *BulkMuteFindingsRequestData) GetAttributesOk() (*BulkMuteFindingsRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *BulkMuteFindingsRequestData) SetAttributes(v BulkMuteFindingsRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *BulkMuteFindingsRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BulkMuteFindingsRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BulkMuteFindingsRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetMeta

`func (o *BulkMuteFindingsRequestData) GetMeta() BulkMuteFindingsRequestMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *BulkMuteFindingsRequestData) GetMetaOk() (*BulkMuteFindingsRequestMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *BulkMuteFindingsRequestData) SetMeta(v BulkMuteFindingsRequestMeta)`

SetMeta sets Meta field to given value.


### GetType

`func (o *BulkMuteFindingsRequestData) GetType() FindingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BulkMuteFindingsRequestData) GetTypeOk() (*FindingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BulkMuteFindingsRequestData) SetType(v FindingType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


