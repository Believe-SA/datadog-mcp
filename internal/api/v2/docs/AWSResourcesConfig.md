# AWSResourcesConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudSecurityPostureManagementCollection** | Pointer to **bool** | Enable Cloud Security Management to scan AWS resources for vulnerabilities, misconfigurations, identity risks, and compliance violations. Defaults to &#x60;false&#x60;. Requires &#x60;extended_collection&#x60; to be set to &#x60;true&#x60;. | [optional] 
**ExtendedCollection** | Pointer to **bool** | Whether Datadog collects additional attributes and configuration information about the resources in your AWS account. Defaults to &#x60;true&#x60;. Required for &#x60;cloud_security_posture_management_collection&#x60;. | [optional] 

## Methods

### NewAWSResourcesConfig

`func NewAWSResourcesConfig() *AWSResourcesConfig`

NewAWSResourcesConfig instantiates a new AWSResourcesConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSResourcesConfigWithDefaults

`func NewAWSResourcesConfigWithDefaults() *AWSResourcesConfig`

NewAWSResourcesConfigWithDefaults instantiates a new AWSResourcesConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudSecurityPostureManagementCollection

`func (o *AWSResourcesConfig) GetCloudSecurityPostureManagementCollection() bool`

GetCloudSecurityPostureManagementCollection returns the CloudSecurityPostureManagementCollection field if non-nil, zero value otherwise.

### GetCloudSecurityPostureManagementCollectionOk

`func (o *AWSResourcesConfig) GetCloudSecurityPostureManagementCollectionOk() (*bool, bool)`

GetCloudSecurityPostureManagementCollectionOk returns a tuple with the CloudSecurityPostureManagementCollection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudSecurityPostureManagementCollection

`func (o *AWSResourcesConfig) SetCloudSecurityPostureManagementCollection(v bool)`

SetCloudSecurityPostureManagementCollection sets CloudSecurityPostureManagementCollection field to given value.

### HasCloudSecurityPostureManagementCollection

`func (o *AWSResourcesConfig) HasCloudSecurityPostureManagementCollection() bool`

HasCloudSecurityPostureManagementCollection returns a boolean if a field has been set.

### GetExtendedCollection

`func (o *AWSResourcesConfig) GetExtendedCollection() bool`

GetExtendedCollection returns the ExtendedCollection field if non-nil, zero value otherwise.

### GetExtendedCollectionOk

`func (o *AWSResourcesConfig) GetExtendedCollectionOk() (*bool, bool)`

GetExtendedCollectionOk returns a tuple with the ExtendedCollection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendedCollection

`func (o *AWSResourcesConfig) SetExtendedCollection(v bool)`

SetExtendedCollection sets ExtendedCollection field to given value.

### HasExtendedCollection

`func (o *AWSResourcesConfig) HasExtendedCollection() bool`

HasExtendedCollection returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


