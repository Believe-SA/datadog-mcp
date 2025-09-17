# DORAListFailuresRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to **time.Time** | Minimum timestamp for requested events. | [optional] 
**Limit** | Pointer to **int32** | Maximum number of events in the response. | [optional] [default to 10]
**Query** | Pointer to **string** | Search query with event platform syntax. | [optional] 
**Sort** | Pointer to **string** | Sort order (prefixed with &#x60;-&#x60; for descending). | [optional] 
**To** | Pointer to **time.Time** | Maximum timestamp for requested events. | [optional] 

## Methods

### NewDORAListFailuresRequestAttributes

`func NewDORAListFailuresRequestAttributes() *DORAListFailuresRequestAttributes`

NewDORAListFailuresRequestAttributes instantiates a new DORAListFailuresRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORAListFailuresRequestAttributesWithDefaults

`func NewDORAListFailuresRequestAttributesWithDefaults() *DORAListFailuresRequestAttributes`

NewDORAListFailuresRequestAttributesWithDefaults instantiates a new DORAListFailuresRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *DORAListFailuresRequestAttributes) GetFrom() time.Time`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *DORAListFailuresRequestAttributes) GetFromOk() (*time.Time, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *DORAListFailuresRequestAttributes) SetFrom(v time.Time)`

SetFrom sets From field to given value.

### HasFrom

`func (o *DORAListFailuresRequestAttributes) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetLimit

`func (o *DORAListFailuresRequestAttributes) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *DORAListFailuresRequestAttributes) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *DORAListFailuresRequestAttributes) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *DORAListFailuresRequestAttributes) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetQuery

`func (o *DORAListFailuresRequestAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *DORAListFailuresRequestAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *DORAListFailuresRequestAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *DORAListFailuresRequestAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetSort

`func (o *DORAListFailuresRequestAttributes) GetSort() string`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *DORAListFailuresRequestAttributes) GetSortOk() (*string, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *DORAListFailuresRequestAttributes) SetSort(v string)`

SetSort sets Sort field to given value.

### HasSort

`func (o *DORAListFailuresRequestAttributes) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetTo

`func (o *DORAListFailuresRequestAttributes) GetTo() time.Time`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *DORAListFailuresRequestAttributes) GetToOk() (*time.Time, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *DORAListFailuresRequestAttributes) SetTo(v time.Time)`

SetTo sets To field to given value.

### HasTo

`func (o *DORAListFailuresRequestAttributes) HasTo() bool`

HasTo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


