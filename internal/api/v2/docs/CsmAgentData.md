# CsmAgentData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CsmAgentsAttributes**](CsmAgentsAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the Agent. | [optional] 
**Type** | Pointer to [**CSMAgentsType**](CSMAgentsType.md) |  | [optional] [default to DATADOG_AGENT]

## Methods

### NewCsmAgentData

`func NewCsmAgentData() *CsmAgentData`

NewCsmAgentData instantiates a new CsmAgentData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCsmAgentDataWithDefaults

`func NewCsmAgentDataWithDefaults() *CsmAgentData`

NewCsmAgentDataWithDefaults instantiates a new CsmAgentData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CsmAgentData) GetAttributes() CsmAgentsAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CsmAgentData) GetAttributesOk() (*CsmAgentsAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CsmAgentData) SetAttributes(v CsmAgentsAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CsmAgentData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CsmAgentData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CsmAgentData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CsmAgentData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CsmAgentData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CsmAgentData) GetType() CSMAgentsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CsmAgentData) GetTypeOk() (*CSMAgentsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CsmAgentData) SetType(v CSMAgentsType)`

SetType sets Type field to given value.

### HasType

`func (o *CsmAgentData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


