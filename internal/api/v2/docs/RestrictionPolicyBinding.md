# RestrictionPolicyBinding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Principals** | **[]string** | An array of principals. A principal is a subject or group of subjects. Each principal is formatted as &#x60;type:id&#x60;. Supported types: &#x60;role&#x60;, &#x60;team&#x60;, &#x60;user&#x60;, and &#x60;org&#x60;. The org ID can be obtained through the api/v2/current_user API. The user principal type accepts service account IDs. | 
**Relation** | **string** | The role/level of access. | 

## Methods

### NewRestrictionPolicyBinding

`func NewRestrictionPolicyBinding(principals []string, relation string, ) *RestrictionPolicyBinding`

NewRestrictionPolicyBinding instantiates a new RestrictionPolicyBinding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRestrictionPolicyBindingWithDefaults

`func NewRestrictionPolicyBindingWithDefaults() *RestrictionPolicyBinding`

NewRestrictionPolicyBindingWithDefaults instantiates a new RestrictionPolicyBinding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrincipals

`func (o *RestrictionPolicyBinding) GetPrincipals() []string`

GetPrincipals returns the Principals field if non-nil, zero value otherwise.

### GetPrincipalsOk

`func (o *RestrictionPolicyBinding) GetPrincipalsOk() (*[]string, bool)`

GetPrincipalsOk returns a tuple with the Principals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrincipals

`func (o *RestrictionPolicyBinding) SetPrincipals(v []string)`

SetPrincipals sets Principals field to given value.


### GetRelation

`func (o *RestrictionPolicyBinding) GetRelation() string`

GetRelation returns the Relation field if non-nil, zero value otherwise.

### GetRelationOk

`func (o *RestrictionPolicyBinding) GetRelationOk() (*string, bool)`

GetRelationOk returns a tuple with the Relation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelation

`func (o *RestrictionPolicyBinding) SetRelation(v string)`

SetRelation sets Relation field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


