# TeamOnCallRespondersIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UserAttributes**](UserAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique identifier of the escalation step. | [optional] 
**Relationships** | Pointer to [**EscalationRelationships**](EscalationRelationships.md) |  | [optional] 
**Type** | [**EscalationType**](EscalationType.md) |  | [default to ESCALATION_POLICY_STEPS]

## Methods

### NewTeamOnCallRespondersIncluded

`func NewTeamOnCallRespondersIncluded(type_ EscalationType, ) *TeamOnCallRespondersIncluded`

NewTeamOnCallRespondersIncluded instantiates a new TeamOnCallRespondersIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamOnCallRespondersIncludedWithDefaults

`func NewTeamOnCallRespondersIncludedWithDefaults() *TeamOnCallRespondersIncluded`

NewTeamOnCallRespondersIncludedWithDefaults instantiates a new TeamOnCallRespondersIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamOnCallRespondersIncluded) GetAttributes() UserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamOnCallRespondersIncluded) GetAttributesOk() (*UserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamOnCallRespondersIncluded) SetAttributes(v UserAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TeamOnCallRespondersIncluded) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *TeamOnCallRespondersIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamOnCallRespondersIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamOnCallRespondersIncluded) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TeamOnCallRespondersIncluded) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *TeamOnCallRespondersIncluded) GetRelationships() EscalationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamOnCallRespondersIncluded) GetRelationshipsOk() (*EscalationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamOnCallRespondersIncluded) SetRelationships(v EscalationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamOnCallRespondersIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamOnCallRespondersIncluded) GetType() EscalationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamOnCallRespondersIncluded) GetTypeOk() (*EscalationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamOnCallRespondersIncluded) SetType(v EscalationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


