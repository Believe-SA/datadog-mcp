# ScheduleTrigger

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RruleExpression** | **string** | Recurrence rule expression for scheduling. | 

## Methods

### NewScheduleTrigger

`func NewScheduleTrigger(rruleExpression string, ) *ScheduleTrigger`

NewScheduleTrigger instantiates a new ScheduleTrigger object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleTriggerWithDefaults

`func NewScheduleTriggerWithDefaults() *ScheduleTrigger`

NewScheduleTriggerWithDefaults instantiates a new ScheduleTrigger object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRruleExpression

`func (o *ScheduleTrigger) GetRruleExpression() string`

GetRruleExpression returns the RruleExpression field if non-nil, zero value otherwise.

### GetRruleExpressionOk

`func (o *ScheduleTrigger) GetRruleExpressionOk() (*string, bool)`

GetRruleExpressionOk returns a tuple with the RruleExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRruleExpression

`func (o *ScheduleTrigger) SetRruleExpression(v string)`

SetRruleExpression sets RruleExpression field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


