# DataRelationshipsTeamsDataItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier of the team in this relationship. | 
**Type** | [**DataRelationshipsTeamsDataItemsType**](DataRelationshipsTeamsDataItemsType.md) |  | [default to TEAMS]

## Methods

### NewDataRelationshipsTeamsDataItems

`func NewDataRelationshipsTeamsDataItems(id string, type_ DataRelationshipsTeamsDataItemsType, ) *DataRelationshipsTeamsDataItems`

NewDataRelationshipsTeamsDataItems instantiates a new DataRelationshipsTeamsDataItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataRelationshipsTeamsDataItemsWithDefaults

`func NewDataRelationshipsTeamsDataItemsWithDefaults() *DataRelationshipsTeamsDataItems`

NewDataRelationshipsTeamsDataItemsWithDefaults instantiates a new DataRelationshipsTeamsDataItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DataRelationshipsTeamsDataItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DataRelationshipsTeamsDataItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DataRelationshipsTeamsDataItems) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DataRelationshipsTeamsDataItems) GetType() DataRelationshipsTeamsDataItemsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DataRelationshipsTeamsDataItems) GetTypeOk() (*DataRelationshipsTeamsDataItemsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DataRelationshipsTeamsDataItems) SetType(v DataRelationshipsTeamsDataItemsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


