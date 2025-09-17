# CloudConfigurationComplianceRuleOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ComplexRule** | Pointer to **bool** | Whether the rule is a complex one. Must be set to true if &#x60;regoRule.resourceTypes&#x60; contains more than one item. Defaults to false.  | [optional] 
**RegoRule** | Pointer to [**CloudConfigurationRegoRule**](CloudConfigurationRegoRule.md) |  | [optional] 
**ResourceType** | Pointer to **string** | Main resource type to be checked by the rule. It should be specified again in &#x60;regoRule.resourceTypes&#x60;.  | [optional] 

## Methods

### NewCloudConfigurationComplianceRuleOptions

`func NewCloudConfigurationComplianceRuleOptions() *CloudConfigurationComplianceRuleOptions`

NewCloudConfigurationComplianceRuleOptions instantiates a new CloudConfigurationComplianceRuleOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudConfigurationComplianceRuleOptionsWithDefaults

`func NewCloudConfigurationComplianceRuleOptionsWithDefaults() *CloudConfigurationComplianceRuleOptions`

NewCloudConfigurationComplianceRuleOptionsWithDefaults instantiates a new CloudConfigurationComplianceRuleOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComplexRule

`func (o *CloudConfigurationComplianceRuleOptions) GetComplexRule() bool`

GetComplexRule returns the ComplexRule field if non-nil, zero value otherwise.

### GetComplexRuleOk

`func (o *CloudConfigurationComplianceRuleOptions) GetComplexRuleOk() (*bool, bool)`

GetComplexRuleOk returns a tuple with the ComplexRule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplexRule

`func (o *CloudConfigurationComplianceRuleOptions) SetComplexRule(v bool)`

SetComplexRule sets ComplexRule field to given value.

### HasComplexRule

`func (o *CloudConfigurationComplianceRuleOptions) HasComplexRule() bool`

HasComplexRule returns a boolean if a field has been set.

### GetRegoRule

`func (o *CloudConfigurationComplianceRuleOptions) GetRegoRule() CloudConfigurationRegoRule`

GetRegoRule returns the RegoRule field if non-nil, zero value otherwise.

### GetRegoRuleOk

`func (o *CloudConfigurationComplianceRuleOptions) GetRegoRuleOk() (*CloudConfigurationRegoRule, bool)`

GetRegoRuleOk returns a tuple with the RegoRule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegoRule

`func (o *CloudConfigurationComplianceRuleOptions) SetRegoRule(v CloudConfigurationRegoRule)`

SetRegoRule sets RegoRule field to given value.

### HasRegoRule

`func (o *CloudConfigurationComplianceRuleOptions) HasRegoRule() bool`

HasRegoRule returns a boolean if a field has been set.

### GetResourceType

`func (o *CloudConfigurationComplianceRuleOptions) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *CloudConfigurationComplianceRuleOptions) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *CloudConfigurationComplianceRuleOptions) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.

### HasResourceType

`func (o *CloudConfigurationComplianceRuleOptions) HasResourceType() bool`

HasResourceType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


