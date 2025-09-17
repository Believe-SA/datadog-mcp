# LeakedKeyAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | **time.Time** | The LeakedKeyAttributes date. | 
**LeakSource** | Pointer to **string** | The LeakedKeyAttributes leak_source. | [optional] 

## Methods

### NewLeakedKeyAttributes

`func NewLeakedKeyAttributes(date time.Time, ) *LeakedKeyAttributes`

NewLeakedKeyAttributes instantiates a new LeakedKeyAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLeakedKeyAttributesWithDefaults

`func NewLeakedKeyAttributesWithDefaults() *LeakedKeyAttributes`

NewLeakedKeyAttributesWithDefaults instantiates a new LeakedKeyAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *LeakedKeyAttributes) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *LeakedKeyAttributes) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *LeakedKeyAttributes) SetDate(v time.Time)`

SetDate sets Date field to given value.


### GetLeakSource

`func (o *LeakedKeyAttributes) GetLeakSource() string`

GetLeakSource returns the LeakSource field if non-nil, zero value otherwise.

### GetLeakSourceOk

`func (o *LeakedKeyAttributes) GetLeakSourceOk() (*string, bool)`

GetLeakSourceOk returns a tuple with the LeakSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeakSource

`func (o *LeakedKeyAttributes) SetLeakSource(v string)`

SetLeakSource sets LeakSource field to given value.

### HasLeakSource

`func (o *LeakedKeyAttributes) HasLeakSource() bool`

HasLeakSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


