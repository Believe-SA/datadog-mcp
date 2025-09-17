# CustomDestinationCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether logs matching this custom destination should be forwarded or not. | [optional] [default to true]
**ForwardTags** | Pointer to **bool** | Whether tags from the forwarded logs should be forwarded or not. | [optional] [default to true]
**ForwardTagsRestrictionList** | Pointer to **[]string** | List of [keys of tags](https://docs.datadoghq.com/getting_started/tagging/#define-tags) to be filtered.  An empty list represents no restriction is in place and either all or no tags will be forwarded depending on &#x60;forward_tags_restriction_list_type&#x60; parameter. | [optional] [default to []]
**ForwardTagsRestrictionListType** | Pointer to [**CustomDestinationAttributeTagsRestrictionListType**](CustomDestinationAttributeTagsRestrictionListType.md) |  | [optional] [default to ALLOW_LIST]
**ForwarderDestination** | [**CustomDestinationForwardDestination**](CustomDestinationForwardDestination.md) |  | 
**Name** | **string** | The custom destination name. | 
**Query** | Pointer to **string** | The custom destination query and filter. Logs matching this query are forwarded to the destination. | [optional] [default to ""]

## Methods

### NewCustomDestinationCreateRequestAttributes

`func NewCustomDestinationCreateRequestAttributes(forwarderDestination CustomDestinationForwardDestination, name string, ) *CustomDestinationCreateRequestAttributes`

NewCustomDestinationCreateRequestAttributes instantiates a new CustomDestinationCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationCreateRequestAttributesWithDefaults

`func NewCustomDestinationCreateRequestAttributesWithDefaults() *CustomDestinationCreateRequestAttributes`

NewCustomDestinationCreateRequestAttributesWithDefaults instantiates a new CustomDestinationCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *CustomDestinationCreateRequestAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CustomDestinationCreateRequestAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CustomDestinationCreateRequestAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CustomDestinationCreateRequestAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetForwardTags

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTags() bool`

GetForwardTags returns the ForwardTags field if non-nil, zero value otherwise.

### GetForwardTagsOk

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTagsOk() (*bool, bool)`

GetForwardTagsOk returns a tuple with the ForwardTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTags

`func (o *CustomDestinationCreateRequestAttributes) SetForwardTags(v bool)`

SetForwardTags sets ForwardTags field to given value.

### HasForwardTags

`func (o *CustomDestinationCreateRequestAttributes) HasForwardTags() bool`

HasForwardTags returns a boolean if a field has been set.

### GetForwardTagsRestrictionList

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTagsRestrictionList() []string`

GetForwardTagsRestrictionList returns the ForwardTagsRestrictionList field if non-nil, zero value otherwise.

### GetForwardTagsRestrictionListOk

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTagsRestrictionListOk() (*[]string, bool)`

GetForwardTagsRestrictionListOk returns a tuple with the ForwardTagsRestrictionList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTagsRestrictionList

`func (o *CustomDestinationCreateRequestAttributes) SetForwardTagsRestrictionList(v []string)`

SetForwardTagsRestrictionList sets ForwardTagsRestrictionList field to given value.

### HasForwardTagsRestrictionList

`func (o *CustomDestinationCreateRequestAttributes) HasForwardTagsRestrictionList() bool`

HasForwardTagsRestrictionList returns a boolean if a field has been set.

### GetForwardTagsRestrictionListType

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTagsRestrictionListType() CustomDestinationAttributeTagsRestrictionListType`

GetForwardTagsRestrictionListType returns the ForwardTagsRestrictionListType field if non-nil, zero value otherwise.

### GetForwardTagsRestrictionListTypeOk

`func (o *CustomDestinationCreateRequestAttributes) GetForwardTagsRestrictionListTypeOk() (*CustomDestinationAttributeTagsRestrictionListType, bool)`

GetForwardTagsRestrictionListTypeOk returns a tuple with the ForwardTagsRestrictionListType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTagsRestrictionListType

`func (o *CustomDestinationCreateRequestAttributes) SetForwardTagsRestrictionListType(v CustomDestinationAttributeTagsRestrictionListType)`

SetForwardTagsRestrictionListType sets ForwardTagsRestrictionListType field to given value.

### HasForwardTagsRestrictionListType

`func (o *CustomDestinationCreateRequestAttributes) HasForwardTagsRestrictionListType() bool`

HasForwardTagsRestrictionListType returns a boolean if a field has been set.

### GetForwarderDestination

`func (o *CustomDestinationCreateRequestAttributes) GetForwarderDestination() CustomDestinationForwardDestination`

GetForwarderDestination returns the ForwarderDestination field if non-nil, zero value otherwise.

### GetForwarderDestinationOk

`func (o *CustomDestinationCreateRequestAttributes) GetForwarderDestinationOk() (*CustomDestinationForwardDestination, bool)`

GetForwarderDestinationOk returns a tuple with the ForwarderDestination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwarderDestination

`func (o *CustomDestinationCreateRequestAttributes) SetForwarderDestination(v CustomDestinationForwardDestination)`

SetForwarderDestination sets ForwarderDestination field to given value.


### GetName

`func (o *CustomDestinationCreateRequestAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomDestinationCreateRequestAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomDestinationCreateRequestAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetQuery

`func (o *CustomDestinationCreateRequestAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *CustomDestinationCreateRequestAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *CustomDestinationCreateRequestAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *CustomDestinationCreateRequestAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


