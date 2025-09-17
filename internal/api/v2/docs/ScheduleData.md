# ScheduleData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ScheduleDataAttributes**](ScheduleDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The schedule&#39;s unique identifier. | [optional] 
**Relationships** | Pointer to [**ScheduleDataRelationships**](ScheduleDataRelationships.md) |  | [optional] 
**Type** | [**ScheduleDataType**](ScheduleDataType.md) |  | [default to SCHEDULES]

## Methods

### NewScheduleData

`func NewScheduleData(type_ ScheduleDataType, ) *ScheduleData`

NewScheduleData instantiates a new ScheduleData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleDataWithDefaults

`func NewScheduleDataWithDefaults() *ScheduleData`

NewScheduleDataWithDefaults instantiates a new ScheduleData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScheduleData) GetAttributes() ScheduleDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScheduleData) GetAttributesOk() (*ScheduleDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScheduleData) SetAttributes(v ScheduleDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ScheduleData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ScheduleData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduleData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *ScheduleData) GetRelationships() ScheduleDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ScheduleData) GetRelationshipsOk() (*ScheduleDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ScheduleData) SetRelationships(v ScheduleDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ScheduleData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ScheduleData) GetType() ScheduleDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleData) GetTypeOk() (*ScheduleDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleData) SetType(v ScheduleDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


