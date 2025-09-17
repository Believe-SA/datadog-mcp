# CreateDataDeletionRequestBodyAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **int64** | Start of requested time window, milliseconds since Unix epoch. | 
**Indexes** | Pointer to **[]string** | List of indexes for the search. If not provided, the search is performed in all indexes. | [optional] 
**Query** | **map[string]string** | Query for creating a data deletion request. | 
**To** | **int64** | End of requested time window, milliseconds since Unix epoch. | 

## Methods

### NewCreateDataDeletionRequestBodyAttributes

`func NewCreateDataDeletionRequestBodyAttributes(from int64, query map[string]string, to int64, ) *CreateDataDeletionRequestBodyAttributes`

NewCreateDataDeletionRequestBodyAttributes instantiates a new CreateDataDeletionRequestBodyAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateDataDeletionRequestBodyAttributesWithDefaults

`func NewCreateDataDeletionRequestBodyAttributesWithDefaults() *CreateDataDeletionRequestBodyAttributes`

NewCreateDataDeletionRequestBodyAttributesWithDefaults instantiates a new CreateDataDeletionRequestBodyAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *CreateDataDeletionRequestBodyAttributes) GetFrom() int64`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *CreateDataDeletionRequestBodyAttributes) GetFromOk() (*int64, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *CreateDataDeletionRequestBodyAttributes) SetFrom(v int64)`

SetFrom sets From field to given value.


### GetIndexes

`func (o *CreateDataDeletionRequestBodyAttributes) GetIndexes() []string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *CreateDataDeletionRequestBodyAttributes) GetIndexesOk() (*[]string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *CreateDataDeletionRequestBodyAttributes) SetIndexes(v []string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *CreateDataDeletionRequestBodyAttributes) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetQuery

`func (o *CreateDataDeletionRequestBodyAttributes) GetQuery() map[string]string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *CreateDataDeletionRequestBodyAttributes) GetQueryOk() (*map[string]string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *CreateDataDeletionRequestBodyAttributes) SetQuery(v map[string]string)`

SetQuery sets Query field to given value.


### GetTo

`func (o *CreateDataDeletionRequestBodyAttributes) GetTo() int64`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *CreateDataDeletionRequestBodyAttributes) GetToOk() (*int64, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *CreateDataDeletionRequestBodyAttributes) SetTo(v int64)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


