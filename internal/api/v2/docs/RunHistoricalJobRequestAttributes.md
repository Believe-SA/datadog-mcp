# RunHistoricalJobRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FromRule** | Pointer to [**JobDefinitionFromRule**](JobDefinitionFromRule.md) |  | [optional] 
**Id** | Pointer to **string** | Request ID. | [optional] 
**JobDefinition** | Pointer to [**JobDefinition**](JobDefinition.md) |  | [optional] 

## Methods

### NewRunHistoricalJobRequestAttributes

`func NewRunHistoricalJobRequestAttributes() *RunHistoricalJobRequestAttributes`

NewRunHistoricalJobRequestAttributes instantiates a new RunHistoricalJobRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRunHistoricalJobRequestAttributesWithDefaults

`func NewRunHistoricalJobRequestAttributesWithDefaults() *RunHistoricalJobRequestAttributes`

NewRunHistoricalJobRequestAttributesWithDefaults instantiates a new RunHistoricalJobRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFromRule

`func (o *RunHistoricalJobRequestAttributes) GetFromRule() JobDefinitionFromRule`

GetFromRule returns the FromRule field if non-nil, zero value otherwise.

### GetFromRuleOk

`func (o *RunHistoricalJobRequestAttributes) GetFromRuleOk() (*JobDefinitionFromRule, bool)`

GetFromRuleOk returns a tuple with the FromRule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromRule

`func (o *RunHistoricalJobRequestAttributes) SetFromRule(v JobDefinitionFromRule)`

SetFromRule sets FromRule field to given value.

### HasFromRule

`func (o *RunHistoricalJobRequestAttributes) HasFromRule() bool`

HasFromRule returns a boolean if a field has been set.

### GetId

`func (o *RunHistoricalJobRequestAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RunHistoricalJobRequestAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RunHistoricalJobRequestAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RunHistoricalJobRequestAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetJobDefinition

`func (o *RunHistoricalJobRequestAttributes) GetJobDefinition() JobDefinition`

GetJobDefinition returns the JobDefinition field if non-nil, zero value otherwise.

### GetJobDefinitionOk

`func (o *RunHistoricalJobRequestAttributes) GetJobDefinitionOk() (*JobDefinition, bool)`

GetJobDefinitionOk returns a tuple with the JobDefinition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobDefinition

`func (o *RunHistoricalJobRequestAttributes) SetJobDefinition(v JobDefinition)`

SetJobDefinition sets JobDefinition field to given value.

### HasJobDefinition

`func (o *RunHistoricalJobRequestAttributes) HasJobDefinition() bool`

HasJobDefinition returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


