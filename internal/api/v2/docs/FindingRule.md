# FindingRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the rule that triggered this finding. | [optional] 
**Name** | Pointer to **string** | The name of the rule that triggered this finding. | [optional] 

## Methods

### NewFindingRule

`func NewFindingRule() *FindingRule`

NewFindingRule instantiates a new FindingRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFindingRuleWithDefaults

`func NewFindingRuleWithDefaults() *FindingRule`

NewFindingRuleWithDefaults instantiates a new FindingRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *FindingRule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FindingRule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FindingRule) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *FindingRule) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *FindingRule) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *FindingRule) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *FindingRule) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *FindingRule) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


