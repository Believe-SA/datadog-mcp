# CustomDestinationUpdateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether logs matching this custom destination should be forwarded or not. | [optional] [default to true]
**ForwardTags** | Pointer to **bool** | Whether tags from the forwarded logs should be forwarded or not. | [optional] [default to true]
**ForwardTagsRestrictionList** | Pointer to **[]string** | List of [keys of tags](https://docs.datadoghq.com/getting_started/tagging/#define-tags) to be restricted from being forwarded. An empty list represents no restriction is in place and either all or no tags will be forwarded depending on &#x60;forward_tags_restriction_list_type&#x60; parameter. | [optional] [default to []]
**ForwardTagsRestrictionListType** | Pointer to [**CustomDestinationAttributeTagsRestrictionListType**](CustomDestinationAttributeTagsRestrictionListType.md) |  | [optional] [default to ALLOW_LIST]
**ForwarderDestination** | Pointer to [**CustomDestinationForwardDestination**](CustomDestinationForwardDestination.md) |  | [optional] 
**Name** | Pointer to **string** | The custom destination name. | [optional] 
**Query** | Pointer to **string** | The custom destination query and filter. Logs matching this query are forwarded to the destination. | [optional] [default to ""]

## Methods

### NewCustomDestinationUpdateRequestAttributes

`func NewCustomDestinationUpdateRequestAttributes() *CustomDestinationUpdateRequestAttributes`

NewCustomDestinationUpdateRequestAttributes instantiates a new CustomDestinationUpdateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationUpdateRequestAttributesWithDefaults

`func NewCustomDestinationUpdateRequestAttributesWithDefaults() *CustomDestinationUpdateRequestAttributes`

NewCustomDestinationUpdateRequestAttributesWithDefaults instantiates a new CustomDestinationUpdateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *CustomDestinationUpdateRequestAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CustomDestinationUpdateRequestAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CustomDestinationUpdateRequestAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CustomDestinationUpdateRequestAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetForwardTags

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTags() bool`

GetForwardTags returns the ForwardTags field if non-nil, zero value otherwise.

### GetForwardTagsOk

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTagsOk() (*bool, bool)`

GetForwardTagsOk returns a tuple with the ForwardTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTags

`func (o *CustomDestinationUpdateRequestAttributes) SetForwardTags(v bool)`

SetForwardTags sets ForwardTags field to given value.

### HasForwardTags

`func (o *CustomDestinationUpdateRequestAttributes) HasForwardTags() bool`

HasForwardTags returns a boolean if a field has been set.

### GetForwardTagsRestrictionList

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTagsRestrictionList() []string`

GetForwardTagsRestrictionList returns the ForwardTagsRestrictionList field if non-nil, zero value otherwise.

### GetForwardTagsRestrictionListOk

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTagsRestrictionListOk() (*[]string, bool)`

GetForwardTagsRestrictionListOk returns a tuple with the ForwardTagsRestrictionList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTagsRestrictionList

`func (o *CustomDestinationUpdateRequestAttributes) SetForwardTagsRestrictionList(v []string)`

SetForwardTagsRestrictionList sets ForwardTagsRestrictionList field to given value.

### HasForwardTagsRestrictionList

`func (o *CustomDestinationUpdateRequestAttributes) HasForwardTagsRestrictionList() bool`

HasForwardTagsRestrictionList returns a boolean if a field has been set.

### GetForwardTagsRestrictionListType

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTagsRestrictionListType() CustomDestinationAttributeTagsRestrictionListType`

GetForwardTagsRestrictionListType returns the ForwardTagsRestrictionListType field if non-nil, zero value otherwise.

### GetForwardTagsRestrictionListTypeOk

`func (o *CustomDestinationUpdateRequestAttributes) GetForwardTagsRestrictionListTypeOk() (*CustomDestinationAttributeTagsRestrictionListType, bool)`

GetForwardTagsRestrictionListTypeOk returns a tuple with the ForwardTagsRestrictionListType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTagsRestrictionListType

`func (o *CustomDestinationUpdateRequestAttributes) SetForwardTagsRestrictionListType(v CustomDestinationAttributeTagsRestrictionListType)`

SetForwardTagsRestrictionListType sets ForwardTagsRestrictionListType field to given value.

### HasForwardTagsRestrictionListType

`func (o *CustomDestinationUpdateRequestAttributes) HasForwardTagsRestrictionListType() bool`

HasForwardTagsRestrictionListType returns a boolean if a field has been set.

### GetForwarderDestination

`func (o *CustomDestinationUpdateRequestAttributes) GetForwarderDestination() CustomDestinationForwardDestination`

GetForwarderDestination returns the ForwarderDestination field if non-nil, zero value otherwise.

### GetForwarderDestinationOk

`func (o *CustomDestinationUpdateRequestAttributes) GetForwarderDestinationOk() (*CustomDestinationForwardDestination, bool)`

GetForwarderDestinationOk returns a tuple with the ForwarderDestination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwarderDestination

`func (o *CustomDestinationUpdateRequestAttributes) SetForwarderDestination(v CustomDestinationForwardDestination)`

SetForwarderDestination sets ForwarderDestination field to given value.

### HasForwarderDestination

`func (o *CustomDestinationUpdateRequestAttributes) HasForwarderDestination() bool`

HasForwarderDestination returns a boolean if a field has been set.

### GetName

`func (o *CustomDestinationUpdateRequestAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomDestinationUpdateRequestAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomDestinationUpdateRequestAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CustomDestinationUpdateRequestAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *CustomDestinationUpdateRequestAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *CustomDestinationUpdateRequestAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *CustomDestinationUpdateRequestAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *CustomDestinationUpdateRequestAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


