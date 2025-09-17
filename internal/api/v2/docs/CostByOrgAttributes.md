# CostByOrgAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountName** | Pointer to **string** | The account name. | [optional] 
**AccountPublicId** | Pointer to **string** | The account public ID. | [optional] 
**Charges** | Pointer to [**[]ChargebackBreakdown**](ChargebackBreakdown.md) | List of charges data reported for the requested month. | [optional] 
**Date** | Pointer to **time.Time** | The month requested. | [optional] 
**OrgName** | Pointer to **string** | The organization name. | [optional] 
**PublicId** | Pointer to **string** | The organization public ID. | [optional] 
**Region** | Pointer to **string** | The region of the Datadog instance that the organization belongs to. | [optional] 
**TotalCost** | Pointer to **float64** | The total cost of products for the month. | [optional] 

## Methods

### NewCostByOrgAttributes

`func NewCostByOrgAttributes() *CostByOrgAttributes`

NewCostByOrgAttributes instantiates a new CostByOrgAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCostByOrgAttributesWithDefaults

`func NewCostByOrgAttributesWithDefaults() *CostByOrgAttributes`

NewCostByOrgAttributesWithDefaults instantiates a new CostByOrgAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountName

`func (o *CostByOrgAttributes) GetAccountName() string`

GetAccountName returns the AccountName field if non-nil, zero value otherwise.

### GetAccountNameOk

`func (o *CostByOrgAttributes) GetAccountNameOk() (*string, bool)`

GetAccountNameOk returns a tuple with the AccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountName

`func (o *CostByOrgAttributes) SetAccountName(v string)`

SetAccountName sets AccountName field to given value.

### HasAccountName

`func (o *CostByOrgAttributes) HasAccountName() bool`

HasAccountName returns a boolean if a field has been set.

### GetAccountPublicId

`func (o *CostByOrgAttributes) GetAccountPublicId() string`

GetAccountPublicId returns the AccountPublicId field if non-nil, zero value otherwise.

### GetAccountPublicIdOk

`func (o *CostByOrgAttributes) GetAccountPublicIdOk() (*string, bool)`

GetAccountPublicIdOk returns a tuple with the AccountPublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountPublicId

`func (o *CostByOrgAttributes) SetAccountPublicId(v string)`

SetAccountPublicId sets AccountPublicId field to given value.

### HasAccountPublicId

`func (o *CostByOrgAttributes) HasAccountPublicId() bool`

HasAccountPublicId returns a boolean if a field has been set.

### GetCharges

`func (o *CostByOrgAttributes) GetCharges() []ChargebackBreakdown`

GetCharges returns the Charges field if non-nil, zero value otherwise.

### GetChargesOk

`func (o *CostByOrgAttributes) GetChargesOk() (*[]ChargebackBreakdown, bool)`

GetChargesOk returns a tuple with the Charges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharges

`func (o *CostByOrgAttributes) SetCharges(v []ChargebackBreakdown)`

SetCharges sets Charges field to given value.

### HasCharges

`func (o *CostByOrgAttributes) HasCharges() bool`

HasCharges returns a boolean if a field has been set.

### GetDate

`func (o *CostByOrgAttributes) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *CostByOrgAttributes) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *CostByOrgAttributes) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *CostByOrgAttributes) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetOrgName

`func (o *CostByOrgAttributes) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *CostByOrgAttributes) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *CostByOrgAttributes) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.

### HasOrgName

`func (o *CostByOrgAttributes) HasOrgName() bool`

HasOrgName returns a boolean if a field has been set.

### GetPublicId

`func (o *CostByOrgAttributes) GetPublicId() string`

GetPublicId returns the PublicId field if non-nil, zero value otherwise.

### GetPublicIdOk

`func (o *CostByOrgAttributes) GetPublicIdOk() (*string, bool)`

GetPublicIdOk returns a tuple with the PublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicId

`func (o *CostByOrgAttributes) SetPublicId(v string)`

SetPublicId sets PublicId field to given value.

### HasPublicId

`func (o *CostByOrgAttributes) HasPublicId() bool`

HasPublicId returns a boolean if a field has been set.

### GetRegion

`func (o *CostByOrgAttributes) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *CostByOrgAttributes) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *CostByOrgAttributes) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *CostByOrgAttributes) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetTotalCost

`func (o *CostByOrgAttributes) GetTotalCost() float64`

GetTotalCost returns the TotalCost field if non-nil, zero value otherwise.

### GetTotalCostOk

`func (o *CostByOrgAttributes) GetTotalCostOk() (*float64, bool)`

GetTotalCostOk returns a tuple with the TotalCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCost

`func (o *CostByOrgAttributes) SetTotalCost(v float64)`

SetTotalCost sets TotalCost field to given value.

### HasTotalCost

`func (o *CostByOrgAttributes) HasTotalCost() bool`

HasTotalCost returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


