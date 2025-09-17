# ActiveBillingDimensionsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Month** | Pointer to **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60;. | [optional] 
**Values** | Pointer to **[]string** | List of active billing dimensions. Example: &#x60;[infra_host, apm_host, serverless_infra]&#x60;. | [optional] 

## Methods

### NewActiveBillingDimensionsAttributes

`func NewActiveBillingDimensionsAttributes() *ActiveBillingDimensionsAttributes`

NewActiveBillingDimensionsAttributes instantiates a new ActiveBillingDimensionsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActiveBillingDimensionsAttributesWithDefaults

`func NewActiveBillingDimensionsAttributesWithDefaults() *ActiveBillingDimensionsAttributes`

NewActiveBillingDimensionsAttributesWithDefaults instantiates a new ActiveBillingDimensionsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonth

`func (o *ActiveBillingDimensionsAttributes) GetMonth() time.Time`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *ActiveBillingDimensionsAttributes) GetMonthOk() (*time.Time, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *ActiveBillingDimensionsAttributes) SetMonth(v time.Time)`

SetMonth sets Month field to given value.

### HasMonth

`func (o *ActiveBillingDimensionsAttributes) HasMonth() bool`

HasMonth returns a boolean if a field has been set.

### GetValues

`func (o *ActiveBillingDimensionsAttributes) GetValues() []string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *ActiveBillingDimensionsAttributes) GetValuesOk() (*[]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *ActiveBillingDimensionsAttributes) SetValues(v []string)`

SetValues sets Values field to given value.

### HasValues

`func (o *ActiveBillingDimensionsAttributes) HasValues() bool`

HasValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


