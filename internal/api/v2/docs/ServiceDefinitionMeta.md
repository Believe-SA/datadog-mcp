# ServiceDefinitionMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GithubHtmlUrl** | Pointer to **string** | GitHub HTML URL. | [optional] 
**IngestedSchemaVersion** | Pointer to **string** | Ingestion schema version. | [optional] 
**IngestionSource** | Pointer to **string** | Ingestion source of the service definition. | [optional] 
**LastModifiedTime** | Pointer to **string** | Last modified time of the service definition. | [optional] 
**Origin** | Pointer to **string** | User defined origin of the service definition. | [optional] 
**OriginDetail** | Pointer to **string** | User defined origin&#39;s detail of the service definition. | [optional] 
**Warnings** | Pointer to [**[]ServiceDefinitionMetaWarnings**](ServiceDefinitionMetaWarnings.md) | A list of schema validation warnings. | [optional] 

## Methods

### NewServiceDefinitionMeta

`func NewServiceDefinitionMeta() *ServiceDefinitionMeta`

NewServiceDefinitionMeta instantiates a new ServiceDefinitionMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionMetaWithDefaults

`func NewServiceDefinitionMetaWithDefaults() *ServiceDefinitionMeta`

NewServiceDefinitionMetaWithDefaults instantiates a new ServiceDefinitionMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGithubHtmlUrl

`func (o *ServiceDefinitionMeta) GetGithubHtmlUrl() string`

GetGithubHtmlUrl returns the GithubHtmlUrl field if non-nil, zero value otherwise.

### GetGithubHtmlUrlOk

`func (o *ServiceDefinitionMeta) GetGithubHtmlUrlOk() (*string, bool)`

GetGithubHtmlUrlOk returns a tuple with the GithubHtmlUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGithubHtmlUrl

`func (o *ServiceDefinitionMeta) SetGithubHtmlUrl(v string)`

SetGithubHtmlUrl sets GithubHtmlUrl field to given value.

### HasGithubHtmlUrl

`func (o *ServiceDefinitionMeta) HasGithubHtmlUrl() bool`

HasGithubHtmlUrl returns a boolean if a field has been set.

### GetIngestedSchemaVersion

`func (o *ServiceDefinitionMeta) GetIngestedSchemaVersion() string`

GetIngestedSchemaVersion returns the IngestedSchemaVersion field if non-nil, zero value otherwise.

### GetIngestedSchemaVersionOk

`func (o *ServiceDefinitionMeta) GetIngestedSchemaVersionOk() (*string, bool)`

GetIngestedSchemaVersionOk returns a tuple with the IngestedSchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngestedSchemaVersion

`func (o *ServiceDefinitionMeta) SetIngestedSchemaVersion(v string)`

SetIngestedSchemaVersion sets IngestedSchemaVersion field to given value.

### HasIngestedSchemaVersion

`func (o *ServiceDefinitionMeta) HasIngestedSchemaVersion() bool`

HasIngestedSchemaVersion returns a boolean if a field has been set.

### GetIngestionSource

`func (o *ServiceDefinitionMeta) GetIngestionSource() string`

GetIngestionSource returns the IngestionSource field if non-nil, zero value otherwise.

### GetIngestionSourceOk

`func (o *ServiceDefinitionMeta) GetIngestionSourceOk() (*string, bool)`

GetIngestionSourceOk returns a tuple with the IngestionSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngestionSource

`func (o *ServiceDefinitionMeta) SetIngestionSource(v string)`

SetIngestionSource sets IngestionSource field to given value.

### HasIngestionSource

`func (o *ServiceDefinitionMeta) HasIngestionSource() bool`

HasIngestionSource returns a boolean if a field has been set.

### GetLastModifiedTime

`func (o *ServiceDefinitionMeta) GetLastModifiedTime() string`

GetLastModifiedTime returns the LastModifiedTime field if non-nil, zero value otherwise.

### GetLastModifiedTimeOk

`func (o *ServiceDefinitionMeta) GetLastModifiedTimeOk() (*string, bool)`

GetLastModifiedTimeOk returns a tuple with the LastModifiedTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedTime

`func (o *ServiceDefinitionMeta) SetLastModifiedTime(v string)`

SetLastModifiedTime sets LastModifiedTime field to given value.

### HasLastModifiedTime

`func (o *ServiceDefinitionMeta) HasLastModifiedTime() bool`

HasLastModifiedTime returns a boolean if a field has been set.

### GetOrigin

`func (o *ServiceDefinitionMeta) GetOrigin() string`

GetOrigin returns the Origin field if non-nil, zero value otherwise.

### GetOriginOk

`func (o *ServiceDefinitionMeta) GetOriginOk() (*string, bool)`

GetOriginOk returns a tuple with the Origin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrigin

`func (o *ServiceDefinitionMeta) SetOrigin(v string)`

SetOrigin sets Origin field to given value.

### HasOrigin

`func (o *ServiceDefinitionMeta) HasOrigin() bool`

HasOrigin returns a boolean if a field has been set.

### GetOriginDetail

`func (o *ServiceDefinitionMeta) GetOriginDetail() string`

GetOriginDetail returns the OriginDetail field if non-nil, zero value otherwise.

### GetOriginDetailOk

`func (o *ServiceDefinitionMeta) GetOriginDetailOk() (*string, bool)`

GetOriginDetailOk returns a tuple with the OriginDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginDetail

`func (o *ServiceDefinitionMeta) SetOriginDetail(v string)`

SetOriginDetail sets OriginDetail field to given value.

### HasOriginDetail

`func (o *ServiceDefinitionMeta) HasOriginDetail() bool`

HasOriginDetail returns a boolean if a field has been set.

### GetWarnings

`func (o *ServiceDefinitionMeta) GetWarnings() []ServiceDefinitionMetaWarnings`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *ServiceDefinitionMeta) GetWarningsOk() (*[]ServiceDefinitionMetaWarnings, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *ServiceDefinitionMeta) SetWarnings(v []ServiceDefinitionMetaWarnings)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *ServiceDefinitionMeta) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


