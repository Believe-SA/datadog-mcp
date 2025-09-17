# IncidentTrigger

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RateLimit** | Pointer to [**TriggerRateLimit**](TriggerRateLimit.md) |  | [optional] 

## Methods

### NewIncidentTrigger

`func NewIncidentTrigger() *IncidentTrigger`

NewIncidentTrigger instantiates a new IncidentTrigger object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTriggerWithDefaults

`func NewIncidentTriggerWithDefaults() *IncidentTrigger`

NewIncidentTriggerWithDefaults instantiates a new IncidentTrigger object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRateLimit

`func (o *IncidentTrigger) GetRateLimit() TriggerRateLimit`

GetRateLimit returns the RateLimit field if non-nil, zero value otherwise.

### GetRateLimitOk

`func (o *IncidentTrigger) GetRateLimitOk() (*TriggerRateLimit, bool)`

GetRateLimitOk returns a tuple with the RateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRateLimit

`func (o *IncidentTrigger) SetRateLimit(v TriggerRateLimit)`

SetRateLimit sets RateLimit field to given value.

### HasRateLimit

`func (o *IncidentTrigger) HasRateLimit() bool`

HasRateLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


