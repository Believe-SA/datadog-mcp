# IPAllowlistEntryAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CidrBlock** | Pointer to **string** | The CIDR block describing the IP range of the entry. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Creation time of the entry. | [optional] [readonly] 
**ModifiedAt** | Pointer to **time.Time** | Time of last entry modification. | [optional] [readonly] 
**Note** | Pointer to **string** | A note describing the IP allowlist entry. | [optional] 

## Methods

### NewIPAllowlistEntryAttributes

`func NewIPAllowlistEntryAttributes() *IPAllowlistEntryAttributes`

NewIPAllowlistEntryAttributes instantiates a new IPAllowlistEntryAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAllowlistEntryAttributesWithDefaults

`func NewIPAllowlistEntryAttributesWithDefaults() *IPAllowlistEntryAttributes`

NewIPAllowlistEntryAttributesWithDefaults instantiates a new IPAllowlistEntryAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCidrBlock

`func (o *IPAllowlistEntryAttributes) GetCidrBlock() string`

GetCidrBlock returns the CidrBlock field if non-nil, zero value otherwise.

### GetCidrBlockOk

`func (o *IPAllowlistEntryAttributes) GetCidrBlockOk() (*string, bool)`

GetCidrBlockOk returns a tuple with the CidrBlock field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCidrBlock

`func (o *IPAllowlistEntryAttributes) SetCidrBlock(v string)`

SetCidrBlock sets CidrBlock field to given value.

### HasCidrBlock

`func (o *IPAllowlistEntryAttributes) HasCidrBlock() bool`

HasCidrBlock returns a boolean if a field has been set.

### GetCreatedAt

`func (o *IPAllowlistEntryAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *IPAllowlistEntryAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *IPAllowlistEntryAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *IPAllowlistEntryAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetModifiedAt

`func (o *IPAllowlistEntryAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *IPAllowlistEntryAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *IPAllowlistEntryAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *IPAllowlistEntryAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetNote

`func (o *IPAllowlistEntryAttributes) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *IPAllowlistEntryAttributes) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *IPAllowlistEntryAttributes) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *IPAllowlistEntryAttributes) HasNote() bool`

HasNote returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


