# TimeRestrictions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Restrictions** | [**[]TimeRestriction**](TimeRestriction.md) | Defines the list of time-based restrictions. | 
**TimeZone** | **string** | Specifies the time zone applicable to the restrictions. | 

## Methods

### NewTimeRestrictions

`func NewTimeRestrictions(restrictions []TimeRestriction, timeZone string, ) *TimeRestrictions`

NewTimeRestrictions instantiates a new TimeRestrictions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeRestrictionsWithDefaults

`func NewTimeRestrictionsWithDefaults() *TimeRestrictions`

NewTimeRestrictionsWithDefaults instantiates a new TimeRestrictions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRestrictions

`func (o *TimeRestrictions) GetRestrictions() []TimeRestriction`

GetRestrictions returns the Restrictions field if non-nil, zero value otherwise.

### GetRestrictionsOk

`func (o *TimeRestrictions) GetRestrictionsOk() (*[]TimeRestriction, bool)`

GetRestrictionsOk returns a tuple with the Restrictions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestrictions

`func (o *TimeRestrictions) SetRestrictions(v []TimeRestriction)`

SetRestrictions sets Restrictions field to given value.


### GetTimeZone

`func (o *TimeRestrictions) GetTimeZone() string`

GetTimeZone returns the TimeZone field if non-nil, zero value otherwise.

### GetTimeZoneOk

`func (o *TimeRestrictions) GetTimeZoneOk() (*string, bool)`

GetTimeZoneOk returns a tuple with the TimeZone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeZone

`func (o *TimeRestrictions) SetTimeZone(v string)`

SetTimeZone sets TimeZone field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


