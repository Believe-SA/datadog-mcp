# SBOMMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Authors** | Pointer to [**[]SBOMMetadataAuthor**](SBOMMetadataAuthor.md) | List of authors of the SBOM. | [optional] 
**Component** | Pointer to [**SBOMMetadataComponent**](SBOMMetadataComponent.md) |  | [optional] 
**Timestamp** | Pointer to **string** | The timestamp of the SBOM creation. | [optional] 

## Methods

### NewSBOMMetadata

`func NewSBOMMetadata() *SBOMMetadata`

NewSBOMMetadata instantiates a new SBOMMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSBOMMetadataWithDefaults

`func NewSBOMMetadataWithDefaults() *SBOMMetadata`

NewSBOMMetadataWithDefaults instantiates a new SBOMMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthors

`func (o *SBOMMetadata) GetAuthors() []SBOMMetadataAuthor`

GetAuthors returns the Authors field if non-nil, zero value otherwise.

### GetAuthorsOk

`func (o *SBOMMetadata) GetAuthorsOk() (*[]SBOMMetadataAuthor, bool)`

GetAuthorsOk returns a tuple with the Authors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthors

`func (o *SBOMMetadata) SetAuthors(v []SBOMMetadataAuthor)`

SetAuthors sets Authors field to given value.

### HasAuthors

`func (o *SBOMMetadata) HasAuthors() bool`

HasAuthors returns a boolean if a field has been set.

### GetComponent

`func (o *SBOMMetadata) GetComponent() SBOMMetadataComponent`

GetComponent returns the Component field if non-nil, zero value otherwise.

### GetComponentOk

`func (o *SBOMMetadata) GetComponentOk() (*SBOMMetadataComponent, bool)`

GetComponentOk returns a tuple with the Component field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponent

`func (o *SBOMMetadata) SetComponent(v SBOMMetadataComponent)`

SetComponent sets Component field to given value.

### HasComponent

`func (o *SBOMMetadata) HasComponent() bool`

HasComponent returns a boolean if a field has been set.

### GetTimestamp

`func (o *SBOMMetadata) GetTimestamp() string`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *SBOMMetadata) GetTimestampOk() (*string, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *SBOMMetadata) SetTimestamp(v string)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *SBOMMetadata) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


