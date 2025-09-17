# AwsCURConfigPatchRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountFilters** | Pointer to [**AccountFilteringConfig**](AccountFilteringConfig.md) |  | [optional] 
**IsEnabled** | Pointer to **bool** | Whether or not the Cloud Cost Management account is enabled. | [optional] 

## Methods

### NewAwsCURConfigPatchRequestAttributes

`func NewAwsCURConfigPatchRequestAttributes() *AwsCURConfigPatchRequestAttributes`

NewAwsCURConfigPatchRequestAttributes instantiates a new AwsCURConfigPatchRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsCURConfigPatchRequestAttributesWithDefaults

`func NewAwsCURConfigPatchRequestAttributesWithDefaults() *AwsCURConfigPatchRequestAttributes`

NewAwsCURConfigPatchRequestAttributesWithDefaults instantiates a new AwsCURConfigPatchRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountFilters

`func (o *AwsCURConfigPatchRequestAttributes) GetAccountFilters() AccountFilteringConfig`

GetAccountFilters returns the AccountFilters field if non-nil, zero value otherwise.

### GetAccountFiltersOk

`func (o *AwsCURConfigPatchRequestAttributes) GetAccountFiltersOk() (*AccountFilteringConfig, bool)`

GetAccountFiltersOk returns a tuple with the AccountFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountFilters

`func (o *AwsCURConfigPatchRequestAttributes) SetAccountFilters(v AccountFilteringConfig)`

SetAccountFilters sets AccountFilters field to given value.

### HasAccountFilters

`func (o *AwsCURConfigPatchRequestAttributes) HasAccountFilters() bool`

HasAccountFilters returns a boolean if a field has been set.

### GetIsEnabled

`func (o *AwsCURConfigPatchRequestAttributes) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *AwsCURConfigPatchRequestAttributes) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *AwsCURConfigPatchRequestAttributes) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *AwsCURConfigPatchRequestAttributes) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


