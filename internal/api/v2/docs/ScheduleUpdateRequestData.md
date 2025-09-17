# ScheduleUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ScheduleUpdateRequestDataAttributes**](ScheduleUpdateRequestDataAttributes.md) |  | 
**Id** | **string** | The ID of the schedule to be updated. | 
**Relationships** | Pointer to [**ScheduleUpdateRequestDataRelationships**](ScheduleUpdateRequestDataRelationships.md) |  | [optional] 
**Type** | [**ScheduleUpdateRequestDataType**](ScheduleUpdateRequestDataType.md) |  | [default to SCHEDULES]

## Methods

### NewScheduleUpdateRequestData

`func NewScheduleUpdateRequestData(attributes ScheduleUpdateRequestDataAttributes, id string, type_ ScheduleUpdateRequestDataType, ) *ScheduleUpdateRequestData`

NewScheduleUpdateRequestData instantiates a new ScheduleUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleUpdateRequestDataWithDefaults

`func NewScheduleUpdateRequestDataWithDefaults() *ScheduleUpdateRequestData`

NewScheduleUpdateRequestDataWithDefaults instantiates a new ScheduleUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScheduleUpdateRequestData) GetAttributes() ScheduleUpdateRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScheduleUpdateRequestData) GetAttributesOk() (*ScheduleUpdateRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScheduleUpdateRequestData) SetAttributes(v ScheduleUpdateRequestDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ScheduleUpdateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleUpdateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleUpdateRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *ScheduleUpdateRequestData) GetRelationships() ScheduleUpdateRequestDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ScheduleUpdateRequestData) GetRelationshipsOk() (*ScheduleUpdateRequestDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ScheduleUpdateRequestData) SetRelationships(v ScheduleUpdateRequestDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ScheduleUpdateRequestData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ScheduleUpdateRequestData) GetType() ScheduleUpdateRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleUpdateRequestData) GetTypeOk() (*ScheduleUpdateRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleUpdateRequestData) SetType(v ScheduleUpdateRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


