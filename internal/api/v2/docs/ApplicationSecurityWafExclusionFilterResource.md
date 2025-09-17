# ApplicationSecurityWafExclusionFilterResource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ApplicationSecurityWafExclusionFilterAttributes**](ApplicationSecurityWafExclusionFilterAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The identifier of the WAF exclusion filter. | [optional] [readonly] 
**Type** | Pointer to [**ApplicationSecurityWafExclusionFilterType**](ApplicationSecurityWafExclusionFilterType.md) |  | [optional] [default to EXCLUSION_FILTER]

## Methods

### NewApplicationSecurityWafExclusionFilterResource

`func NewApplicationSecurityWafExclusionFilterResource() *ApplicationSecurityWafExclusionFilterResource`

NewApplicationSecurityWafExclusionFilterResource instantiates a new ApplicationSecurityWafExclusionFilterResource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterResourceWithDefaults

`func NewApplicationSecurityWafExclusionFilterResourceWithDefaults() *ApplicationSecurityWafExclusionFilterResource`

NewApplicationSecurityWafExclusionFilterResourceWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterResource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ApplicationSecurityWafExclusionFilterResource) GetAttributes() ApplicationSecurityWafExclusionFilterAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ApplicationSecurityWafExclusionFilterResource) GetAttributesOk() (*ApplicationSecurityWafExclusionFilterAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ApplicationSecurityWafExclusionFilterResource) SetAttributes(v ApplicationSecurityWafExclusionFilterAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ApplicationSecurityWafExclusionFilterResource) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ApplicationSecurityWafExclusionFilterResource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApplicationSecurityWafExclusionFilterResource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApplicationSecurityWafExclusionFilterResource) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApplicationSecurityWafExclusionFilterResource) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ApplicationSecurityWafExclusionFilterResource) GetType() ApplicationSecurityWafExclusionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApplicationSecurityWafExclusionFilterResource) GetTypeOk() (*ApplicationSecurityWafExclusionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApplicationSecurityWafExclusionFilterResource) SetType(v ApplicationSecurityWafExclusionFilterType)`

SetType sets Type field to given value.

### HasType

`func (o *ApplicationSecurityWafExclusionFilterResource) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


