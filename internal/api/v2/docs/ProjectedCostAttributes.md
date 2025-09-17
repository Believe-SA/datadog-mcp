# ProjectedCostAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountName** | Pointer to **string** | The account name. | [optional] 
**AccountPublicId** | Pointer to **string** | The account public ID. | [optional] 
**Charges** | Pointer to [**[]ChargebackBreakdown**](ChargebackBreakdown.md) | List of charges data reported for the requested month. | [optional] 
**Date** | Pointer to **time.Time** | The month requested. | [optional] 
**OrgName** | Pointer to **string** | The organization name. | [optional] 
**ProjectedTotalCost** | Pointer to **float64** | The total projected cost of products for the month. | [optional] 
**PublicId** | Pointer to **string** | The organization public ID. | [optional] 
**Region** | Pointer to **string** | The region of the Datadog instance that the organization belongs to. | [optional] 

## Methods

### NewProjectedCostAttributes

`func NewProjectedCostAttributes() *ProjectedCostAttributes`

NewProjectedCostAttributes instantiates a new ProjectedCostAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectedCostAttributesWithDefaults

`func NewProjectedCostAttributesWithDefaults() *ProjectedCostAttributes`

NewProjectedCostAttributesWithDefaults instantiates a new ProjectedCostAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountName

`func (o *ProjectedCostAttributes) GetAccountName() string`

GetAccountName returns the AccountName field if non-nil, zero value otherwise.

### GetAccountNameOk

`func (o *ProjectedCostAttributes) GetAccountNameOk() (*string, bool)`

GetAccountNameOk returns a tuple with the AccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountName

`func (o *ProjectedCostAttributes) SetAccountName(v string)`

SetAccountName sets AccountName field to given value.

### HasAccountName

`func (o *ProjectedCostAttributes) HasAccountName() bool`

HasAccountName returns a boolean if a field has been set.

### GetAccountPublicId

`func (o *ProjectedCostAttributes) GetAccountPublicId() string`

GetAccountPublicId returns the AccountPublicId field if non-nil, zero value otherwise.

### GetAccountPublicIdOk

`func (o *ProjectedCostAttributes) GetAccountPublicIdOk() (*string, bool)`

GetAccountPublicIdOk returns a tuple with the AccountPublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountPublicId

`func (o *ProjectedCostAttributes) SetAccountPublicId(v string)`

SetAccountPublicId sets AccountPublicId field to given value.

### HasAccountPublicId

`func (o *ProjectedCostAttributes) HasAccountPublicId() bool`

HasAccountPublicId returns a boolean if a field has been set.

### GetCharges

`func (o *ProjectedCostAttributes) GetCharges() []ChargebackBreakdown`

GetCharges returns the Charges field if non-nil, zero value otherwise.

### GetChargesOk

`func (o *ProjectedCostAttributes) GetChargesOk() (*[]ChargebackBreakdown, bool)`

GetChargesOk returns a tuple with the Charges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharges

`func (o *ProjectedCostAttributes) SetCharges(v []ChargebackBreakdown)`

SetCharges sets Charges field to given value.

### HasCharges

`func (o *ProjectedCostAttributes) HasCharges() bool`

HasCharges returns a boolean if a field has been set.

### GetDate

`func (o *ProjectedCostAttributes) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ProjectedCostAttributes) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ProjectedCostAttributes) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *ProjectedCostAttributes) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetOrgName

`func (o *ProjectedCostAttributes) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *ProjectedCostAttributes) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *ProjectedCostAttributes) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.

### HasOrgName

`func (o *ProjectedCostAttributes) HasOrgName() bool`

HasOrgName returns a boolean if a field has been set.

### GetProjectedTotalCost

`func (o *ProjectedCostAttributes) GetProjectedTotalCost() float64`

GetProjectedTotalCost returns the ProjectedTotalCost field if non-nil, zero value otherwise.

### GetProjectedTotalCostOk

`func (o *ProjectedCostAttributes) GetProjectedTotalCostOk() (*float64, bool)`

GetProjectedTotalCostOk returns a tuple with the ProjectedTotalCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectedTotalCost

`func (o *ProjectedCostAttributes) SetProjectedTotalCost(v float64)`

SetProjectedTotalCost sets ProjectedTotalCost field to given value.

### HasProjectedTotalCost

`func (o *ProjectedCostAttributes) HasProjectedTotalCost() bool`

HasProjectedTotalCost returns a boolean if a field has been set.

### GetPublicId

`func (o *ProjectedCostAttributes) GetPublicId() string`

GetPublicId returns the PublicId field if non-nil, zero value otherwise.

### GetPublicIdOk

`func (o *ProjectedCostAttributes) GetPublicIdOk() (*string, bool)`

GetPublicIdOk returns a tuple with the PublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicId

`func (o *ProjectedCostAttributes) SetPublicId(v string)`

SetPublicId sets PublicId field to given value.

### HasPublicId

`func (o *ProjectedCostAttributes) HasPublicId() bool`

HasPublicId returns a boolean if a field has been set.

### GetRegion

`func (o *ProjectedCostAttributes) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ProjectedCostAttributes) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ProjectedCostAttributes) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ProjectedCostAttributes) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


