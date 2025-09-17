# CloudConfigurationRegoRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Policy** | **string** | The policy written in &#x60;rego&#x60;, see: https://www.openpolicyagent.org/docs/latest/policy-language/ | 
**ResourceTypes** | **[]string** | List of resource types that will be evaluated upon. Must have at least one element. | 

## Methods

### NewCloudConfigurationRegoRule

`func NewCloudConfigurationRegoRule(policy string, resourceTypes []string, ) *CloudConfigurationRegoRule`

NewCloudConfigurationRegoRule instantiates a new CloudConfigurationRegoRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudConfigurationRegoRuleWithDefaults

`func NewCloudConfigurationRegoRuleWithDefaults() *CloudConfigurationRegoRule`

NewCloudConfigurationRegoRuleWithDefaults instantiates a new CloudConfigurationRegoRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPolicy

`func (o *CloudConfigurationRegoRule) GetPolicy() string`

GetPolicy returns the Policy field if non-nil, zero value otherwise.

### GetPolicyOk

`func (o *CloudConfigurationRegoRule) GetPolicyOk() (*string, bool)`

GetPolicyOk returns a tuple with the Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicy

`func (o *CloudConfigurationRegoRule) SetPolicy(v string)`

SetPolicy sets Policy field to given value.


### GetResourceTypes

`func (o *CloudConfigurationRegoRule) GetResourceTypes() []string`

GetResourceTypes returns the ResourceTypes field if non-nil, zero value otherwise.

### GetResourceTypesOk

`func (o *CloudConfigurationRegoRule) GetResourceTypesOk() (*[]string, bool)`

GetResourceTypesOk returns a tuple with the ResourceTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceTypes

`func (o *CloudConfigurationRegoRule) SetResourceTypes(v []string)`

SetResourceTypes sets ResourceTypes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


