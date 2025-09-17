# MonthlyCostAttributionAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Month** | Pointer to **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60;. | [optional] 
**OrgName** | Pointer to **string** | The name of the organization. | [optional] 
**PublicId** | Pointer to **string** | The organization public ID. | [optional] 
**TagConfigSource** | Pointer to **string** | The source of the cost attribution tag configuration and the selected tags in the format &#x60;&lt;source_org_name&gt;:::&lt;selected tag 1&gt;///&lt;selected tag 2&gt;///&lt;selected tag 3&gt;&#x60;. | [optional] 
**Tags** | Pointer to **map[string][]string** | Tag keys and values. A &#x60;null&#x60; value here means that the requested tag breakdown cannot be applied because it does not match the [tags configured for usage attribution](https://docs.datadoghq.com/account_management/billing/usage_attribution/#getting-started). In this scenario the API returns the total cost, not broken down by tags. | [optional] 
**UpdatedAt** | Pointer to **string** | Shows the most recent hour in the current months for all organizations for which all costs were calculated. | [optional] 
**Values** | Pointer to **map[string]interface{}** | Fields in Cost Attribution by tag(s). Example: &#x60;infra_host_on_demand_cost&#x60;, &#x60;infra_host_committed_cost&#x60;, &#x60;infra_host_total_cost&#x60;, &#x60;infra_host_percentage_in_org&#x60;, &#x60;infra_host_percentage_in_account&#x60;. | [optional] 

## Methods

### NewMonthlyCostAttributionAttributes

`func NewMonthlyCostAttributionAttributes() *MonthlyCostAttributionAttributes`

NewMonthlyCostAttributionAttributes instantiates a new MonthlyCostAttributionAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonthlyCostAttributionAttributesWithDefaults

`func NewMonthlyCostAttributionAttributesWithDefaults() *MonthlyCostAttributionAttributes`

NewMonthlyCostAttributionAttributesWithDefaults instantiates a new MonthlyCostAttributionAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonth

`func (o *MonthlyCostAttributionAttributes) GetMonth() time.Time`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *MonthlyCostAttributionAttributes) GetMonthOk() (*time.Time, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *MonthlyCostAttributionAttributes) SetMonth(v time.Time)`

SetMonth sets Month field to given value.

### HasMonth

`func (o *MonthlyCostAttributionAttributes) HasMonth() bool`

HasMonth returns a boolean if a field has been set.

### GetOrgName

`func (o *MonthlyCostAttributionAttributes) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *MonthlyCostAttributionAttributes) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *MonthlyCostAttributionAttributes) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.

### HasOrgName

`func (o *MonthlyCostAttributionAttributes) HasOrgName() bool`

HasOrgName returns a boolean if a field has been set.

### GetPublicId

`func (o *MonthlyCostAttributionAttributes) GetPublicId() string`

GetPublicId returns the PublicId field if non-nil, zero value otherwise.

### GetPublicIdOk

`func (o *MonthlyCostAttributionAttributes) GetPublicIdOk() (*string, bool)`

GetPublicIdOk returns a tuple with the PublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicId

`func (o *MonthlyCostAttributionAttributes) SetPublicId(v string)`

SetPublicId sets PublicId field to given value.

### HasPublicId

`func (o *MonthlyCostAttributionAttributes) HasPublicId() bool`

HasPublicId returns a boolean if a field has been set.

### GetTagConfigSource

`func (o *MonthlyCostAttributionAttributes) GetTagConfigSource() string`

GetTagConfigSource returns the TagConfigSource field if non-nil, zero value otherwise.

### GetTagConfigSourceOk

`func (o *MonthlyCostAttributionAttributes) GetTagConfigSourceOk() (*string, bool)`

GetTagConfigSourceOk returns a tuple with the TagConfigSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagConfigSource

`func (o *MonthlyCostAttributionAttributes) SetTagConfigSource(v string)`

SetTagConfigSource sets TagConfigSource field to given value.

### HasTagConfigSource

`func (o *MonthlyCostAttributionAttributes) HasTagConfigSource() bool`

HasTagConfigSource returns a boolean if a field has been set.

### GetTags

`func (o *MonthlyCostAttributionAttributes) GetTags() map[string][]string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MonthlyCostAttributionAttributes) GetTagsOk() (*map[string][]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MonthlyCostAttributionAttributes) SetTags(v map[string][]string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MonthlyCostAttributionAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *MonthlyCostAttributionAttributes) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *MonthlyCostAttributionAttributes) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUpdatedAt

`func (o *MonthlyCostAttributionAttributes) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *MonthlyCostAttributionAttributes) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *MonthlyCostAttributionAttributes) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *MonthlyCostAttributionAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetValues

`func (o *MonthlyCostAttributionAttributes) GetValues() map[string]interface{}`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *MonthlyCostAttributionAttributes) GetValuesOk() (*map[string]interface{}, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *MonthlyCostAttributionAttributes) SetValues(v map[string]interface{})`

SetValues sets Values field to given value.

### HasValues

`func (o *MonthlyCostAttributionAttributes) HasValues() bool`

HasValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


