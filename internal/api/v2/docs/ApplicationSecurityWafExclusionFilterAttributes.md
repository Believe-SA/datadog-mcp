# ApplicationSecurityWafExclusionFilterAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | A description for the exclusion filter. | [optional] 
**Enabled** | Pointer to **bool** | Indicates whether the exclusion filter is enabled. | [optional] 
**EventQuery** | Pointer to **string** | The event query matched by the legacy exclusion filter. Cannot be created nor updated. | [optional] 
**IpList** | Pointer to **[]string** | The client IP addresses matched by the exclusion filter (CIDR notation is supported). | [optional] 
**Metadata** | Pointer to [**ApplicationSecurityWafExclusionFilterMetadata**](ApplicationSecurityWafExclusionFilterMetadata.md) |  | [optional] 
**OnMatch** | Pointer to [**ApplicationSecurityWafExclusionFilterOnMatch**](ApplicationSecurityWafExclusionFilterOnMatch.md) |  | [optional] 
**Parameters** | Pointer to **[]string** | A list of parameters matched by the exclusion filter in the HTTP query string and HTTP request body. Nested parameters can be matched by joining fields with a dot character. | [optional] 
**PathGlob** | Pointer to **string** | The HTTP path glob expression matched by the exclusion filter. | [optional] 
**RulesTarget** | Pointer to [**[]ApplicationSecurityWafExclusionFilterRulesTarget**](ApplicationSecurityWafExclusionFilterRulesTarget.md) | The WAF rules targeted by the exclusion filter. | [optional] 
**Scope** | Pointer to [**[]ApplicationSecurityWafExclusionFilterScope**](ApplicationSecurityWafExclusionFilterScope.md) | The services where the exclusion filter is deployed. | [optional] 
**SearchQuery** | Pointer to **string** | Generated event search query for traces matching the exclusion filter. | [optional] [readonly] 

## Methods

### NewApplicationSecurityWafExclusionFilterAttributes

`func NewApplicationSecurityWafExclusionFilterAttributes() *ApplicationSecurityWafExclusionFilterAttributes`

NewApplicationSecurityWafExclusionFilterAttributes instantiates a new ApplicationSecurityWafExclusionFilterAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterAttributesWithDefaults

`func NewApplicationSecurityWafExclusionFilterAttributesWithDefaults() *ApplicationSecurityWafExclusionFilterAttributes`

NewApplicationSecurityWafExclusionFilterAttributesWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEventQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetEventQuery() string`

GetEventQuery returns the EventQuery field if non-nil, zero value otherwise.

### GetEventQueryOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetEventQueryOk() (*string, bool)`

GetEventQueryOk returns a tuple with the EventQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetEventQuery(v string)`

SetEventQuery sets EventQuery field to given value.

### HasEventQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasEventQuery() bool`

HasEventQuery returns a boolean if a field has been set.

### GetIpList

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetIpList() []string`

GetIpList returns the IpList field if non-nil, zero value otherwise.

### GetIpListOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetIpListOk() (*[]string, bool)`

GetIpListOk returns a tuple with the IpList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpList

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetIpList(v []string)`

SetIpList sets IpList field to given value.

### HasIpList

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasIpList() bool`

HasIpList returns a boolean if a field has been set.

### GetMetadata

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetMetadata() ApplicationSecurityWafExclusionFilterMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetMetadataOk() (*ApplicationSecurityWafExclusionFilterMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetMetadata(v ApplicationSecurityWafExclusionFilterMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetOnMatch

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetOnMatch() ApplicationSecurityWafExclusionFilterOnMatch`

GetOnMatch returns the OnMatch field if non-nil, zero value otherwise.

### GetOnMatchOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetOnMatchOk() (*ApplicationSecurityWafExclusionFilterOnMatch, bool)`

GetOnMatchOk returns a tuple with the OnMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnMatch

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetOnMatch(v ApplicationSecurityWafExclusionFilterOnMatch)`

SetOnMatch sets OnMatch field to given value.

### HasOnMatch

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasOnMatch() bool`

HasOnMatch returns a boolean if a field has been set.

### GetParameters

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetParameters() []string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetParametersOk() (*[]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetParameters(v []string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### GetPathGlob

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetPathGlob() string`

GetPathGlob returns the PathGlob field if non-nil, zero value otherwise.

### GetPathGlobOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetPathGlobOk() (*string, bool)`

GetPathGlobOk returns a tuple with the PathGlob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathGlob

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetPathGlob(v string)`

SetPathGlob sets PathGlob field to given value.

### HasPathGlob

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasPathGlob() bool`

HasPathGlob returns a boolean if a field has been set.

### GetRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetRulesTarget() []ApplicationSecurityWafExclusionFilterRulesTarget`

GetRulesTarget returns the RulesTarget field if non-nil, zero value otherwise.

### GetRulesTargetOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetRulesTargetOk() (*[]ApplicationSecurityWafExclusionFilterRulesTarget, bool)`

GetRulesTargetOk returns a tuple with the RulesTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetRulesTarget(v []ApplicationSecurityWafExclusionFilterRulesTarget)`

SetRulesTarget sets RulesTarget field to given value.

### HasRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasRulesTarget() bool`

HasRulesTarget returns a boolean if a field has been set.

### GetScope

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetScope() []ApplicationSecurityWafExclusionFilterScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetScopeOk() (*[]ApplicationSecurityWafExclusionFilterScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetScope(v []ApplicationSecurityWafExclusionFilterScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetSearchQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetSearchQuery() string`

GetSearchQuery returns the SearchQuery field if non-nil, zero value otherwise.

### GetSearchQueryOk

`func (o *ApplicationSecurityWafExclusionFilterAttributes) GetSearchQueryOk() (*string, bool)`

GetSearchQueryOk returns a tuple with the SearchQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) SetSearchQuery(v string)`

SetSearchQuery sets SearchQuery field to given value.

### HasSearchQuery

`func (o *ApplicationSecurityWafExclusionFilterAttributes) HasSearchQuery() bool`

HasSearchQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


