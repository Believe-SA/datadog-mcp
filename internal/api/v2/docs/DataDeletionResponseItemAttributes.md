# DataDeletionResponseItemAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **string** | Creation time of the deletion request. | 
**CreatedBy** | **string** | User who created the deletion request. | 
**FromTime** | **int64** | Start of requested time window, milliseconds since Unix epoch. | 
**Indexes** | Pointer to **[]string** | List of indexes for the search. If not provided, the search is performed in all indexes. | [optional] 
**IsCreated** | **bool** | Whether the deletion request is fully created or not. It can take several minutes to fully create a deletion request depending on the target query and timeframe. | 
**OrgId** | **int64** | Organization ID. | 
**Product** | **string** | Product name. | 
**Query** | **string** | Query for creating a data deletion request. | 
**StartingAt** | **string** | Starting time of the process to delete the requested data. | 
**Status** | **string** | Status of the deletion request. | 
**ToTime** | **int64** | End of requested time window, milliseconds since Unix epoch. | 
**TotalUnrestricted** | **int64** | Total number of elements to be deleted. Only the data accessible to the current user that matches the query and timeframe provided will be deleted. | 
**UpdatedAt** | **string** | Update time of the deletion request. | 

## Methods

### NewDataDeletionResponseItemAttributes

`func NewDataDeletionResponseItemAttributes(createdAt string, createdBy string, fromTime int64, isCreated bool, orgId int64, product string, query string, startingAt string, status string, toTime int64, totalUnrestricted int64, updatedAt string, ) *DataDeletionResponseItemAttributes`

NewDataDeletionResponseItemAttributes instantiates a new DataDeletionResponseItemAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataDeletionResponseItemAttributesWithDefaults

`func NewDataDeletionResponseItemAttributesWithDefaults() *DataDeletionResponseItemAttributes`

NewDataDeletionResponseItemAttributesWithDefaults instantiates a new DataDeletionResponseItemAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *DataDeletionResponseItemAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DataDeletionResponseItemAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DataDeletionResponseItemAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetCreatedBy

`func (o *DataDeletionResponseItemAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *DataDeletionResponseItemAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *DataDeletionResponseItemAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetFromTime

`func (o *DataDeletionResponseItemAttributes) GetFromTime() int64`

GetFromTime returns the FromTime field if non-nil, zero value otherwise.

### GetFromTimeOk

`func (o *DataDeletionResponseItemAttributes) GetFromTimeOk() (*int64, bool)`

GetFromTimeOk returns a tuple with the FromTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromTime

`func (o *DataDeletionResponseItemAttributes) SetFromTime(v int64)`

SetFromTime sets FromTime field to given value.


### GetIndexes

`func (o *DataDeletionResponseItemAttributes) GetIndexes() []string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *DataDeletionResponseItemAttributes) GetIndexesOk() (*[]string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *DataDeletionResponseItemAttributes) SetIndexes(v []string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *DataDeletionResponseItemAttributes) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetIsCreated

`func (o *DataDeletionResponseItemAttributes) GetIsCreated() bool`

GetIsCreated returns the IsCreated field if non-nil, zero value otherwise.

### GetIsCreatedOk

`func (o *DataDeletionResponseItemAttributes) GetIsCreatedOk() (*bool, bool)`

GetIsCreatedOk returns a tuple with the IsCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCreated

`func (o *DataDeletionResponseItemAttributes) SetIsCreated(v bool)`

SetIsCreated sets IsCreated field to given value.


### GetOrgId

`func (o *DataDeletionResponseItemAttributes) GetOrgId() int64`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *DataDeletionResponseItemAttributes) GetOrgIdOk() (*int64, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *DataDeletionResponseItemAttributes) SetOrgId(v int64)`

SetOrgId sets OrgId field to given value.


### GetProduct

`func (o *DataDeletionResponseItemAttributes) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *DataDeletionResponseItemAttributes) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *DataDeletionResponseItemAttributes) SetProduct(v string)`

SetProduct sets Product field to given value.


### GetQuery

`func (o *DataDeletionResponseItemAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *DataDeletionResponseItemAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *DataDeletionResponseItemAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetStartingAt

`func (o *DataDeletionResponseItemAttributes) GetStartingAt() string`

GetStartingAt returns the StartingAt field if non-nil, zero value otherwise.

### GetStartingAtOk

`func (o *DataDeletionResponseItemAttributes) GetStartingAtOk() (*string, bool)`

GetStartingAtOk returns a tuple with the StartingAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartingAt

`func (o *DataDeletionResponseItemAttributes) SetStartingAt(v string)`

SetStartingAt sets StartingAt field to given value.


### GetStatus

`func (o *DataDeletionResponseItemAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DataDeletionResponseItemAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DataDeletionResponseItemAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetToTime

`func (o *DataDeletionResponseItemAttributes) GetToTime() int64`

GetToTime returns the ToTime field if non-nil, zero value otherwise.

### GetToTimeOk

`func (o *DataDeletionResponseItemAttributes) GetToTimeOk() (*int64, bool)`

GetToTimeOk returns a tuple with the ToTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToTime

`func (o *DataDeletionResponseItemAttributes) SetToTime(v int64)`

SetToTime sets ToTime field to given value.


### GetTotalUnrestricted

`func (o *DataDeletionResponseItemAttributes) GetTotalUnrestricted() int64`

GetTotalUnrestricted returns the TotalUnrestricted field if non-nil, zero value otherwise.

### GetTotalUnrestrictedOk

`func (o *DataDeletionResponseItemAttributes) GetTotalUnrestrictedOk() (*int64, bool)`

GetTotalUnrestrictedOk returns a tuple with the TotalUnrestricted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalUnrestricted

`func (o *DataDeletionResponseItemAttributes) SetTotalUnrestricted(v int64)`

SetTotalUnrestricted sets TotalUnrestricted field to given value.


### GetUpdatedAt

`func (o *DataDeletionResponseItemAttributes) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *DataDeletionResponseItemAttributes) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *DataDeletionResponseItemAttributes) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


