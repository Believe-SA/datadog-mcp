# TeamRoutingRulesRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**TeamRoutingRulesRequestDataAttributes**](TeamRoutingRulesRequestDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Specifies the unique identifier for this set of team routing rules. | [optional] 
**Type** | [**TeamRoutingRulesRequestDataType**](TeamRoutingRulesRequestDataType.md) |  | [default to TEAM_ROUTING_RULES]

## Methods

### NewTeamRoutingRulesRequestData

`func NewTeamRoutingRulesRequestData(type_ TeamRoutingRulesRequestDataType, ) *TeamRoutingRulesRequestData`

NewTeamRoutingRulesRequestData instantiates a new TeamRoutingRulesRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamRoutingRulesRequestDataWithDefaults

`func NewTeamRoutingRulesRequestDataWithDefaults() *TeamRoutingRulesRequestData`

NewTeamRoutingRulesRequestDataWithDefaults instantiates a new TeamRoutingRulesRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamRoutingRulesRequestData) GetAttributes() TeamRoutingRulesRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamRoutingRulesRequestData) GetAttributesOk() (*TeamRoutingRulesRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamRoutingRulesRequestData) SetAttributes(v TeamRoutingRulesRequestDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TeamRoutingRulesRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *TeamRoutingRulesRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamRoutingRulesRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamRoutingRulesRequestData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TeamRoutingRulesRequestData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *TeamRoutingRulesRequestData) GetType() TeamRoutingRulesRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamRoutingRulesRequestData) GetTypeOk() (*TeamRoutingRulesRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamRoutingRulesRequestData) SetType(v TeamRoutingRulesRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


