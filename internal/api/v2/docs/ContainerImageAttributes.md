# ContainerImageAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContainerCount** | Pointer to **int64** | Number of containers running the image. | [optional] 
**ImageFlavors** | Pointer to [**[]ContainerImageFlavor**](ContainerImageFlavor.md) | List of platform-specific images associated with the image record. The list contains more than 1 entry for multi-architecture images. | [optional] 
**ImageTags** | Pointer to **[]string** | List of image tags associated with the Container Image. | [optional] 
**ImagesBuiltAt** | Pointer to **[]string** | List of build times associated with the Container Image. The list contains more than 1 entry for multi-architecture images. | [optional] 
**Name** | Pointer to **string** | Name of the Container Image. | [optional] 
**OsArchitectures** | Pointer to **[]string** | List of Operating System architectures supported by the Container Image. | [optional] 
**OsNames** | Pointer to **[]string** | List of Operating System names supported by the Container Image. | [optional] 
**OsVersions** | Pointer to **[]string** | List of Operating System versions supported by the Container Image. | [optional] 
**PublishedAt** | Pointer to **string** | Time the image was pushed to the container registry. | [optional] 
**Registry** | Pointer to **string** | Registry the Container Image was pushed to. | [optional] 
**RepoDigest** | Pointer to **string** | Digest of the compressed image manifest. | [optional] 
**Repository** | Pointer to **string** | Repository where the Container Image is stored in. | [optional] 
**ShortImage** | Pointer to **string** | Short version of the Container Image name. | [optional] 
**Sizes** | Pointer to **[]int64** | List of size for each platform-specific image associated with the image record. The list contains more than 1 entry for multi-architecture images. | [optional] 
**Sources** | Pointer to **[]string** | List of sources where the Container Image was collected from. | [optional] 
**Tags** | Pointer to **[]string** | List of tags associated with the Container Image. | [optional] 
**VulnerabilityCount** | Pointer to [**ContainerImageVulnerabilities**](ContainerImageVulnerabilities.md) |  | [optional] 

## Methods

### NewContainerImageAttributes

`func NewContainerImageAttributes() *ContainerImageAttributes`

NewContainerImageAttributes instantiates a new ContainerImageAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageAttributesWithDefaults

`func NewContainerImageAttributesWithDefaults() *ContainerImageAttributes`

NewContainerImageAttributesWithDefaults instantiates a new ContainerImageAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContainerCount

`func (o *ContainerImageAttributes) GetContainerCount() int64`

GetContainerCount returns the ContainerCount field if non-nil, zero value otherwise.

### GetContainerCountOk

`func (o *ContainerImageAttributes) GetContainerCountOk() (*int64, bool)`

GetContainerCountOk returns a tuple with the ContainerCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerCount

`func (o *ContainerImageAttributes) SetContainerCount(v int64)`

SetContainerCount sets ContainerCount field to given value.

### HasContainerCount

`func (o *ContainerImageAttributes) HasContainerCount() bool`

HasContainerCount returns a boolean if a field has been set.

### GetImageFlavors

`func (o *ContainerImageAttributes) GetImageFlavors() []ContainerImageFlavor`

GetImageFlavors returns the ImageFlavors field if non-nil, zero value otherwise.

### GetImageFlavorsOk

`func (o *ContainerImageAttributes) GetImageFlavorsOk() (*[]ContainerImageFlavor, bool)`

GetImageFlavorsOk returns a tuple with the ImageFlavors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageFlavors

`func (o *ContainerImageAttributes) SetImageFlavors(v []ContainerImageFlavor)`

SetImageFlavors sets ImageFlavors field to given value.

### HasImageFlavors

`func (o *ContainerImageAttributes) HasImageFlavors() bool`

HasImageFlavors returns a boolean if a field has been set.

### GetImageTags

`func (o *ContainerImageAttributes) GetImageTags() []string`

GetImageTags returns the ImageTags field if non-nil, zero value otherwise.

### GetImageTagsOk

`func (o *ContainerImageAttributes) GetImageTagsOk() (*[]string, bool)`

GetImageTagsOk returns a tuple with the ImageTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageTags

`func (o *ContainerImageAttributes) SetImageTags(v []string)`

SetImageTags sets ImageTags field to given value.

### HasImageTags

`func (o *ContainerImageAttributes) HasImageTags() bool`

HasImageTags returns a boolean if a field has been set.

### GetImagesBuiltAt

`func (o *ContainerImageAttributes) GetImagesBuiltAt() []string`

GetImagesBuiltAt returns the ImagesBuiltAt field if non-nil, zero value otherwise.

### GetImagesBuiltAtOk

`func (o *ContainerImageAttributes) GetImagesBuiltAtOk() (*[]string, bool)`

GetImagesBuiltAtOk returns a tuple with the ImagesBuiltAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImagesBuiltAt

`func (o *ContainerImageAttributes) SetImagesBuiltAt(v []string)`

SetImagesBuiltAt sets ImagesBuiltAt field to given value.

### HasImagesBuiltAt

`func (o *ContainerImageAttributes) HasImagesBuiltAt() bool`

HasImagesBuiltAt returns a boolean if a field has been set.

### GetName

`func (o *ContainerImageAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ContainerImageAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ContainerImageAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ContainerImageAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOsArchitectures

`func (o *ContainerImageAttributes) GetOsArchitectures() []string`

GetOsArchitectures returns the OsArchitectures field if non-nil, zero value otherwise.

### GetOsArchitecturesOk

`func (o *ContainerImageAttributes) GetOsArchitecturesOk() (*[]string, bool)`

GetOsArchitecturesOk returns a tuple with the OsArchitectures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsArchitectures

`func (o *ContainerImageAttributes) SetOsArchitectures(v []string)`

SetOsArchitectures sets OsArchitectures field to given value.

### HasOsArchitectures

`func (o *ContainerImageAttributes) HasOsArchitectures() bool`

HasOsArchitectures returns a boolean if a field has been set.

### GetOsNames

`func (o *ContainerImageAttributes) GetOsNames() []string`

GetOsNames returns the OsNames field if non-nil, zero value otherwise.

### GetOsNamesOk

`func (o *ContainerImageAttributes) GetOsNamesOk() (*[]string, bool)`

GetOsNamesOk returns a tuple with the OsNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsNames

`func (o *ContainerImageAttributes) SetOsNames(v []string)`

SetOsNames sets OsNames field to given value.

### HasOsNames

`func (o *ContainerImageAttributes) HasOsNames() bool`

HasOsNames returns a boolean if a field has been set.

### GetOsVersions

`func (o *ContainerImageAttributes) GetOsVersions() []string`

GetOsVersions returns the OsVersions field if non-nil, zero value otherwise.

### GetOsVersionsOk

`func (o *ContainerImageAttributes) GetOsVersionsOk() (*[]string, bool)`

GetOsVersionsOk returns a tuple with the OsVersions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersions

`func (o *ContainerImageAttributes) SetOsVersions(v []string)`

SetOsVersions sets OsVersions field to given value.

### HasOsVersions

`func (o *ContainerImageAttributes) HasOsVersions() bool`

HasOsVersions returns a boolean if a field has been set.

### GetPublishedAt

`func (o *ContainerImageAttributes) GetPublishedAt() string`

GetPublishedAt returns the PublishedAt field if non-nil, zero value otherwise.

### GetPublishedAtOk

`func (o *ContainerImageAttributes) GetPublishedAtOk() (*string, bool)`

GetPublishedAtOk returns a tuple with the PublishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedAt

`func (o *ContainerImageAttributes) SetPublishedAt(v string)`

SetPublishedAt sets PublishedAt field to given value.

### HasPublishedAt

`func (o *ContainerImageAttributes) HasPublishedAt() bool`

HasPublishedAt returns a boolean if a field has been set.

### GetRegistry

`func (o *ContainerImageAttributes) GetRegistry() string`

GetRegistry returns the Registry field if non-nil, zero value otherwise.

### GetRegistryOk

`func (o *ContainerImageAttributes) GetRegistryOk() (*string, bool)`

GetRegistryOk returns a tuple with the Registry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistry

`func (o *ContainerImageAttributes) SetRegistry(v string)`

SetRegistry sets Registry field to given value.

### HasRegistry

`func (o *ContainerImageAttributes) HasRegistry() bool`

HasRegistry returns a boolean if a field has been set.

### GetRepoDigest

`func (o *ContainerImageAttributes) GetRepoDigest() string`

GetRepoDigest returns the RepoDigest field if non-nil, zero value otherwise.

### GetRepoDigestOk

`func (o *ContainerImageAttributes) GetRepoDigestOk() (*string, bool)`

GetRepoDigestOk returns a tuple with the RepoDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepoDigest

`func (o *ContainerImageAttributes) SetRepoDigest(v string)`

SetRepoDigest sets RepoDigest field to given value.

### HasRepoDigest

`func (o *ContainerImageAttributes) HasRepoDigest() bool`

HasRepoDigest returns a boolean if a field has been set.

### GetRepository

`func (o *ContainerImageAttributes) GetRepository() string`

GetRepository returns the Repository field if non-nil, zero value otherwise.

### GetRepositoryOk

`func (o *ContainerImageAttributes) GetRepositoryOk() (*string, bool)`

GetRepositoryOk returns a tuple with the Repository field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepository

`func (o *ContainerImageAttributes) SetRepository(v string)`

SetRepository sets Repository field to given value.

### HasRepository

`func (o *ContainerImageAttributes) HasRepository() bool`

HasRepository returns a boolean if a field has been set.

### GetShortImage

`func (o *ContainerImageAttributes) GetShortImage() string`

GetShortImage returns the ShortImage field if non-nil, zero value otherwise.

### GetShortImageOk

`func (o *ContainerImageAttributes) GetShortImageOk() (*string, bool)`

GetShortImageOk returns a tuple with the ShortImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortImage

`func (o *ContainerImageAttributes) SetShortImage(v string)`

SetShortImage sets ShortImage field to given value.

### HasShortImage

`func (o *ContainerImageAttributes) HasShortImage() bool`

HasShortImage returns a boolean if a field has been set.

### GetSizes

`func (o *ContainerImageAttributes) GetSizes() []int64`

GetSizes returns the Sizes field if non-nil, zero value otherwise.

### GetSizesOk

`func (o *ContainerImageAttributes) GetSizesOk() (*[]int64, bool)`

GetSizesOk returns a tuple with the Sizes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizes

`func (o *ContainerImageAttributes) SetSizes(v []int64)`

SetSizes sets Sizes field to given value.

### HasSizes

`func (o *ContainerImageAttributes) HasSizes() bool`

HasSizes returns a boolean if a field has been set.

### GetSources

`func (o *ContainerImageAttributes) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *ContainerImageAttributes) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *ContainerImageAttributes) SetSources(v []string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *ContainerImageAttributes) HasSources() bool`

HasSources returns a boolean if a field has been set.

### GetTags

`func (o *ContainerImageAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ContainerImageAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ContainerImageAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ContainerImageAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetVulnerabilityCount

`func (o *ContainerImageAttributes) GetVulnerabilityCount() ContainerImageVulnerabilities`

GetVulnerabilityCount returns the VulnerabilityCount field if non-nil, zero value otherwise.

### GetVulnerabilityCountOk

`func (o *ContainerImageAttributes) GetVulnerabilityCountOk() (*ContainerImageVulnerabilities, bool)`

GetVulnerabilityCountOk returns a tuple with the VulnerabilityCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnerabilityCount

`func (o *ContainerImageAttributes) SetVulnerabilityCount(v ContainerImageVulnerabilities)`

SetVulnerabilityCount sets VulnerabilityCount field to given value.

### HasVulnerabilityCount

`func (o *ContainerImageAttributes) HasVulnerabilityCount() bool`

HasVulnerabilityCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


