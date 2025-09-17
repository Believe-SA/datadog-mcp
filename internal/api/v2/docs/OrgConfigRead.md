# OrgConfigRead

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OrgConfigReadAttributes**](OrgConfigReadAttributes.md) |  | 
**Id** | **string** | A unique identifier for an Org Config. | 
**Type** | [**OrgConfigType**](OrgConfigType.md) |  | 

## Methods

### NewOrgConfigRead

`func NewOrgConfigRead(attributes OrgConfigReadAttributes, id string, type_ OrgConfigType, ) *OrgConfigRead`

NewOrgConfigRead instantiates a new OrgConfigRead object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgConfigReadWithDefaults

`func NewOrgConfigReadWithDefaults() *OrgConfigRead`

NewOrgConfigReadWithDefaults instantiates a new OrgConfigRead object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OrgConfigRead) GetAttributes() OrgConfigReadAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OrgConfigRead) GetAttributesOk() (*OrgConfigReadAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OrgConfigRead) SetAttributes(v OrgConfigReadAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *OrgConfigRead) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrgConfigRead) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrgConfigRead) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *OrgConfigRead) GetType() OrgConfigType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OrgConfigRead) GetTypeOk() (*OrgConfigType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OrgConfigRead) SetType(v OrgConfigType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


