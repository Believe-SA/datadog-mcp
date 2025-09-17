# RestrictionPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RestrictionPolicyAttributes**](RestrictionPolicyAttributes.md) |  | 
**Id** | **string** | The identifier, always equivalent to the value specified in the &#x60;resource_id&#x60; path parameter. | 
**Type** | [**RestrictionPolicyType**](RestrictionPolicyType.md) |  | [default to RESTRICTION_POLICY]

## Methods

### NewRestrictionPolicy

`func NewRestrictionPolicy(attributes RestrictionPolicyAttributes, id string, type_ RestrictionPolicyType, ) *RestrictionPolicy`

NewRestrictionPolicy instantiates a new RestrictionPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRestrictionPolicyWithDefaults

`func NewRestrictionPolicyWithDefaults() *RestrictionPolicy`

NewRestrictionPolicyWithDefaults instantiates a new RestrictionPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RestrictionPolicy) GetAttributes() RestrictionPolicyAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RestrictionPolicy) GetAttributesOk() (*RestrictionPolicyAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RestrictionPolicy) SetAttributes(v RestrictionPolicyAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RestrictionPolicy) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RestrictionPolicy) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RestrictionPolicy) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RestrictionPolicy) GetType() RestrictionPolicyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RestrictionPolicy) GetTypeOk() (*RestrictionPolicyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RestrictionPolicy) SetType(v RestrictionPolicyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


