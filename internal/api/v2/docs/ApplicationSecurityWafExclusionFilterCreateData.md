# ApplicationSecurityWafExclusionFilterCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ApplicationSecurityWafExclusionFilterCreateAttributes**](ApplicationSecurityWafExclusionFilterCreateAttributes.md) |  | 
**Type** | [**ApplicationSecurityWafExclusionFilterType**](ApplicationSecurityWafExclusionFilterType.md) |  | [default to EXCLUSION_FILTER]

## Methods

### NewApplicationSecurityWafExclusionFilterCreateData

`func NewApplicationSecurityWafExclusionFilterCreateData(attributes ApplicationSecurityWafExclusionFilterCreateAttributes, type_ ApplicationSecurityWafExclusionFilterType, ) *ApplicationSecurityWafExclusionFilterCreateData`

NewApplicationSecurityWafExclusionFilterCreateData instantiates a new ApplicationSecurityWafExclusionFilterCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterCreateDataWithDefaults

`func NewApplicationSecurityWafExclusionFilterCreateDataWithDefaults() *ApplicationSecurityWafExclusionFilterCreateData`

NewApplicationSecurityWafExclusionFilterCreateDataWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ApplicationSecurityWafExclusionFilterCreateData) GetAttributes() ApplicationSecurityWafExclusionFilterCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ApplicationSecurityWafExclusionFilterCreateData) GetAttributesOk() (*ApplicationSecurityWafExclusionFilterCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ApplicationSecurityWafExclusionFilterCreateData) SetAttributes(v ApplicationSecurityWafExclusionFilterCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *ApplicationSecurityWafExclusionFilterCreateData) GetType() ApplicationSecurityWafExclusionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApplicationSecurityWafExclusionFilterCreateData) GetTypeOk() (*ApplicationSecurityWafExclusionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApplicationSecurityWafExclusionFilterCreateData) SetType(v ApplicationSecurityWafExclusionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


