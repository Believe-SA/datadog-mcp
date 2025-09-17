# UserTeamAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProvisionedBy** | Pointer to **NullableString** | The mechanism responsible for provisioning the team relationship. Possible values: null for added by a user, \&quot;service_account\&quot; if added by a service account, and \&quot;saml_mapping\&quot; if provisioned via SAML mapping. | [optional] [readonly] 
**ProvisionedById** | Pointer to **NullableString** | UUID of the User or Service Account who provisioned this team membership, or null if provisioned via SAML mapping. | [optional] [readonly] 
**Role** | Pointer to [**NullableUserTeamRole**](UserTeamRole.md) |  | [optional] 

## Methods

### NewUserTeamAttributes

`func NewUserTeamAttributes() *UserTeamAttributes`

NewUserTeamAttributes instantiates a new UserTeamAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamAttributesWithDefaults

`func NewUserTeamAttributesWithDefaults() *UserTeamAttributes`

NewUserTeamAttributesWithDefaults instantiates a new UserTeamAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProvisionedBy

`func (o *UserTeamAttributes) GetProvisionedBy() string`

GetProvisionedBy returns the ProvisionedBy field if non-nil, zero value otherwise.

### GetProvisionedByOk

`func (o *UserTeamAttributes) GetProvisionedByOk() (*string, bool)`

GetProvisionedByOk returns a tuple with the ProvisionedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvisionedBy

`func (o *UserTeamAttributes) SetProvisionedBy(v string)`

SetProvisionedBy sets ProvisionedBy field to given value.

### HasProvisionedBy

`func (o *UserTeamAttributes) HasProvisionedBy() bool`

HasProvisionedBy returns a boolean if a field has been set.

### SetProvisionedByNil

`func (o *UserTeamAttributes) SetProvisionedByNil(b bool)`

 SetProvisionedByNil sets the value for ProvisionedBy to be an explicit nil

### UnsetProvisionedBy
`func (o *UserTeamAttributes) UnsetProvisionedBy()`

UnsetProvisionedBy ensures that no value is present for ProvisionedBy, not even an explicit nil
### GetProvisionedById

`func (o *UserTeamAttributes) GetProvisionedById() string`

GetProvisionedById returns the ProvisionedById field if non-nil, zero value otherwise.

### GetProvisionedByIdOk

`func (o *UserTeamAttributes) GetProvisionedByIdOk() (*string, bool)`

GetProvisionedByIdOk returns a tuple with the ProvisionedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvisionedById

`func (o *UserTeamAttributes) SetProvisionedById(v string)`

SetProvisionedById sets ProvisionedById field to given value.

### HasProvisionedById

`func (o *UserTeamAttributes) HasProvisionedById() bool`

HasProvisionedById returns a boolean if a field has been set.

### SetProvisionedByIdNil

`func (o *UserTeamAttributes) SetProvisionedByIdNil(b bool)`

 SetProvisionedByIdNil sets the value for ProvisionedById to be an explicit nil

### UnsetProvisionedById
`func (o *UserTeamAttributes) UnsetProvisionedById()`

UnsetProvisionedById ensures that no value is present for ProvisionedById, not even an explicit nil
### GetRole

`func (o *UserTeamAttributes) GetRole() UserTeamRole`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *UserTeamAttributes) GetRoleOk() (*UserTeamRole, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *UserTeamAttributes) SetRole(v UserTeamRole)`

SetRole sets Role field to given value.

### HasRole

`func (o *UserTeamAttributes) HasRole() bool`

HasRole returns a boolean if a field has been set.

### SetRoleNil

`func (o *UserTeamAttributes) SetRoleNil(b bool)`

 SetRoleNil sets the value for Role to be an explicit nil

### UnsetRole
`func (o *UserTeamAttributes) UnsetRole()`

UnsetRole ensures that no value is present for Role, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


