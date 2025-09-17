# DORAListDeploymentsRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to **time.Time** | Minimum timestamp for requested events. | [optional] 
**Limit** | Pointer to **int32** | Maximum number of events in the response. | [optional] [default to 10]
**Query** | Pointer to **string** | Search query with event platform syntax. | [optional] 
**Sort** | Pointer to **string** | Sort order (prefixed with &#x60;-&#x60; for descending). | [optional] 
**To** | Pointer to **time.Time** | Maximum timestamp for requested events. | [optional] 

## Methods

### NewDORAListDeploymentsRequestAttributes

`func NewDORAListDeploymentsRequestAttributes() *DORAListDeploymentsRequestAttributes`

NewDORAListDeploymentsRequestAttributes instantiates a new DORAListDeploymentsRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORAListDeploymentsRequestAttributesWithDefaults

`func NewDORAListDeploymentsRequestAttributesWithDefaults() *DORAListDeploymentsRequestAttributes`

NewDORAListDeploymentsRequestAttributesWithDefaults instantiates a new DORAListDeploymentsRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *DORAListDeploymentsRequestAttributes) GetFrom() time.Time`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *DORAListDeploymentsRequestAttributes) GetFromOk() (*time.Time, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *DORAListDeploymentsRequestAttributes) SetFrom(v time.Time)`

SetFrom sets From field to given value.

### HasFrom

`func (o *DORAListDeploymentsRequestAttributes) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetLimit

`func (o *DORAListDeploymentsRequestAttributes) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *DORAListDeploymentsRequestAttributes) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *DORAListDeploymentsRequestAttributes) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *DORAListDeploymentsRequestAttributes) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetQuery

`func (o *DORAListDeploymentsRequestAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *DORAListDeploymentsRequestAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *DORAListDeploymentsRequestAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *DORAListDeploymentsRequestAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetSort

`func (o *DORAListDeploymentsRequestAttributes) GetSort() string`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *DORAListDeploymentsRequestAttributes) GetSortOk() (*string, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *DORAListDeploymentsRequestAttributes) SetSort(v string)`

SetSort sets Sort field to given value.

### HasSort

`func (o *DORAListDeploymentsRequestAttributes) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetTo

`func (o *DORAListDeploymentsRequestAttributes) GetTo() time.Time`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *DORAListDeploymentsRequestAttributes) GetToOk() (*time.Time, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *DORAListDeploymentsRequestAttributes) SetTo(v time.Time)`

SetTo sets To field to given value.

### HasTo

`func (o *DORAListDeploymentsRequestAttributes) HasTo() bool`

HasTo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


