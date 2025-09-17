# BillingDimensionsMappingBodyItemAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Endpoints** | Pointer to [**[]BillingDimensionsMappingBodyItemAttributesEndpointsItems**](BillingDimensionsMappingBodyItemAttributesEndpointsItems.md) | List of supported endpoints with their keys mapped to the billing_dimension. | [optional] 
**InAppLabel** | Pointer to **string** | Label used for the billing dimension in the Plan &amp; Usage charts. | [optional] 
**Timestamp** | Pointer to **time.Time** | Month in ISO-8601 format, UTC, and precise to the second: &#x60;[YYYY-MM-DDThh:mm:ss]&#x60;. | [optional] 

## Methods

### NewBillingDimensionsMappingBodyItemAttributes

`func NewBillingDimensionsMappingBodyItemAttributes() *BillingDimensionsMappingBodyItemAttributes`

NewBillingDimensionsMappingBodyItemAttributes instantiates a new BillingDimensionsMappingBodyItemAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBillingDimensionsMappingBodyItemAttributesWithDefaults

`func NewBillingDimensionsMappingBodyItemAttributesWithDefaults() *BillingDimensionsMappingBodyItemAttributes`

NewBillingDimensionsMappingBodyItemAttributesWithDefaults instantiates a new BillingDimensionsMappingBodyItemAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndpoints

`func (o *BillingDimensionsMappingBodyItemAttributes) GetEndpoints() []BillingDimensionsMappingBodyItemAttributesEndpointsItems`

GetEndpoints returns the Endpoints field if non-nil, zero value otherwise.

### GetEndpointsOk

`func (o *BillingDimensionsMappingBodyItemAttributes) GetEndpointsOk() (*[]BillingDimensionsMappingBodyItemAttributesEndpointsItems, bool)`

GetEndpointsOk returns a tuple with the Endpoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoints

`func (o *BillingDimensionsMappingBodyItemAttributes) SetEndpoints(v []BillingDimensionsMappingBodyItemAttributesEndpointsItems)`

SetEndpoints sets Endpoints field to given value.

### HasEndpoints

`func (o *BillingDimensionsMappingBodyItemAttributes) HasEndpoints() bool`

HasEndpoints returns a boolean if a field has been set.

### GetInAppLabel

`func (o *BillingDimensionsMappingBodyItemAttributes) GetInAppLabel() string`

GetInAppLabel returns the InAppLabel field if non-nil, zero value otherwise.

### GetInAppLabelOk

`func (o *BillingDimensionsMappingBodyItemAttributes) GetInAppLabelOk() (*string, bool)`

GetInAppLabelOk returns a tuple with the InAppLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInAppLabel

`func (o *BillingDimensionsMappingBodyItemAttributes) SetInAppLabel(v string)`

SetInAppLabel sets InAppLabel field to given value.

### HasInAppLabel

`func (o *BillingDimensionsMappingBodyItemAttributes) HasInAppLabel() bool`

HasInAppLabel returns a boolean if a field has been set.

### GetTimestamp

`func (o *BillingDimensionsMappingBodyItemAttributes) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *BillingDimensionsMappingBodyItemAttributes) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *BillingDimensionsMappingBodyItemAttributes) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *BillingDimensionsMappingBodyItemAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


