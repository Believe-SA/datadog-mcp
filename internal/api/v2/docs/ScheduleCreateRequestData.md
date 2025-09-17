# ScheduleCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ScheduleCreateRequestDataAttributes**](ScheduleCreateRequestDataAttributes.md) |  | 
**Relationships** | Pointer to [**ScheduleCreateRequestDataRelationships**](ScheduleCreateRequestDataRelationships.md) |  | [optional] 
**Type** | [**ScheduleCreateRequestDataType**](ScheduleCreateRequestDataType.md) |  | [default to SCHEDULES]

## Methods

### NewScheduleCreateRequestData

`func NewScheduleCreateRequestData(attributes ScheduleCreateRequestDataAttributes, type_ ScheduleCreateRequestDataType, ) *ScheduleCreateRequestData`

NewScheduleCreateRequestData instantiates a new ScheduleCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleCreateRequestDataWithDefaults

`func NewScheduleCreateRequestDataWithDefaults() *ScheduleCreateRequestData`

NewScheduleCreateRequestDataWithDefaults instantiates a new ScheduleCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScheduleCreateRequestData) GetAttributes() ScheduleCreateRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScheduleCreateRequestData) GetAttributesOk() (*ScheduleCreateRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScheduleCreateRequestData) SetAttributes(v ScheduleCreateRequestDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *ScheduleCreateRequestData) GetRelationships() ScheduleCreateRequestDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ScheduleCreateRequestData) GetRelationshipsOk() (*ScheduleCreateRequestDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ScheduleCreateRequestData) SetRelationships(v ScheduleCreateRequestDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ScheduleCreateRequestData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ScheduleCreateRequestData) GetType() ScheduleCreateRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleCreateRequestData) GetTypeOk() (*ScheduleCreateRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleCreateRequestData) SetType(v ScheduleCreateRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


