# EscalationTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Specifies the unique identifier of the schedule resource. | 
**Type** | [**ScheduleTargetType**](ScheduleTargetType.md) |  | [default to SCHEDULES]

## Methods

### NewEscalationTarget

`func NewEscalationTarget(id string, type_ ScheduleTargetType, ) *EscalationTarget`

NewEscalationTarget instantiates a new EscalationTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationTargetWithDefaults

`func NewEscalationTargetWithDefaults() *EscalationTarget`

NewEscalationTargetWithDefaults instantiates a new EscalationTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EscalationTarget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationTarget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationTarget) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *EscalationTarget) GetType() ScheduleTargetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationTarget) GetTypeOk() (*ScheduleTargetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationTarget) SetType(v ScheduleTargetType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


