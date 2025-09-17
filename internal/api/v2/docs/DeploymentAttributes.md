# DeploymentAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppVersionId** | Pointer to **string** | The version ID of the app that was published. For an unpublished app, this is always the nil UUID (&#x60;00000000-0000-0000-0000-000000000000&#x60;). | [optional] 

## Methods

### NewDeploymentAttributes

`func NewDeploymentAttributes() *DeploymentAttributes`

NewDeploymentAttributes instantiates a new DeploymentAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentAttributesWithDefaults

`func NewDeploymentAttributesWithDefaults() *DeploymentAttributes`

NewDeploymentAttributesWithDefaults instantiates a new DeploymentAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppVersionId

`func (o *DeploymentAttributes) GetAppVersionId() string`

GetAppVersionId returns the AppVersionId field if non-nil, zero value otherwise.

### GetAppVersionIdOk

`func (o *DeploymentAttributes) GetAppVersionIdOk() (*string, bool)`

GetAppVersionIdOk returns a tuple with the AppVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppVersionId

`func (o *DeploymentAttributes) SetAppVersionId(v string)`

SetAppVersionId sets AppVersionId field to given value.

### HasAppVersionId

`func (o *DeploymentAttributes) HasAppVersionId() bool`

HasAppVersionId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


