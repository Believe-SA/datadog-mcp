# CreatePageRequestDataAttributesTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** | Identifier for the target (for example, team handle or user ID). | [optional] 
**Type** | Pointer to [**OnCallPageTargetType**](OnCallPageTargetType.md) |  | [optional] 

## Methods

### NewCreatePageRequestDataAttributesTarget

`func NewCreatePageRequestDataAttributesTarget() *CreatePageRequestDataAttributesTarget`

NewCreatePageRequestDataAttributesTarget instantiates a new CreatePageRequestDataAttributesTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePageRequestDataAttributesTargetWithDefaults

`func NewCreatePageRequestDataAttributesTargetWithDefaults() *CreatePageRequestDataAttributesTarget`

NewCreatePageRequestDataAttributesTargetWithDefaults instantiates a new CreatePageRequestDataAttributesTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *CreatePageRequestDataAttributesTarget) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *CreatePageRequestDataAttributesTarget) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *CreatePageRequestDataAttributesTarget) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *CreatePageRequestDataAttributesTarget) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetType

`func (o *CreatePageRequestDataAttributesTarget) GetType() OnCallPageTargetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreatePageRequestDataAttributesTarget) GetTypeOk() (*OnCallPageTargetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreatePageRequestDataAttributesTarget) SetType(v OnCallPageTargetType)`

SetType sets Type field to given value.

### HasType

`func (o *CreatePageRequestDataAttributesTarget) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


