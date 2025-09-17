# ObservabilityPipelineConfigDestinationItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType.md) |  | [default to CROWDSTRIKE_NEXT_GEN_SIEM]
**Auth** | [**ObservabilityPipelineAwsAuth**](ObservabilityPipelineAwsAuth.md) |  | 
**Bucket** | **string** | Name of the Amazon S3 bucket in Security Lake (3-63 characters). | 
**KeyPrefix** | Pointer to **string** | Optional prefix for object keys within the GCS bucket. | [optional] 
**Region** | **string** | AWS region of the S3 bucket. | 
**StorageClass** | [**ObservabilityPipelineGoogleCloudStorageDestinationStorageClass**](ObservabilityPipelineGoogleCloudStorageDestinationStorageClass.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Acl** | [**ObservabilityPipelineGoogleCloudStorageDestinationAcl**](ObservabilityPipelineGoogleCloudStorageDestinationAcl.md) |  | 
**Metadata** | Pointer to [**[]ObservabilityPipelineMetadataEntry**](ObservabilityPipelineMetadataEntry.md) | Custom metadata to attach to each object uploaded to the GCS bucket. | [optional] 
**AutoExtractTimestamp** | Pointer to **bool** | If &#x60;true&#x60;, Splunk tries to extract timestamps from incoming log events. If &#x60;false&#x60;, Splunk assigns the time the event was received.  | [optional] 
**Encoding** | [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding.md) |  | 
**Index** | Pointer to **string** | Optional name of the Splunk index where logs are written. | [optional] 
**Sourcetype** | Pointer to **string** | The Splunk sourcetype to assign to log events. | [optional] 
**HeaderCustomFields** | Pointer to [**[]ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem**](ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem.md) | A list of custom headers to include in the request to Sumo Logic. | [optional] 
**HeaderHostName** | Pointer to **string** | Optional override for the host name header. | [optional] 
**HeaderSourceCategory** | Pointer to **string** | Optional override for the source category header. | [optional] 
**HeaderSourceName** | Pointer to **string** | Optional override for the source name header. | [optional] 
**ApiVersion** | Pointer to [**ObservabilityPipelineElasticsearchDestinationApiVersion**](ObservabilityPipelineElasticsearchDestinationApiVersion.md) |  | [optional] 
**BulkIndex** | Pointer to **string** | The index to write logs to. | [optional] 
**Keepalive** | Pointer to **int64** | Optional socket keepalive duration in milliseconds. | [optional] 
**BlobPrefix** | Pointer to **string** | Optional prefix for blobs written to the container. | [optional] 
**ContainerName** | **string** | The name of the Azure Blob Storage container to store logs in. | 
**ClientId** | **string** | Azure AD client ID used for authentication. | 
**DcrImmutableId** | **string** | The immutable ID of the Data Collection Rule (DCR). | 
**Table** | **string** | The name of the Log Analytics table where logs are sent. | 
**TenantId** | **string** | Azure AD tenant ID. | 
**CustomerId** | **string** | The Google Chronicle customer ID. | 
**LogType** | Pointer to **string** | The log type metadata associated with the Chronicle destination. | [optional] 
**Framing** | [**ObservabilityPipelineSocketDestinationFraming**](ObservabilityPipelineSocketDestinationFraming.md) |  | 
**Mode** | [**ObservabilityPipelineSocketDestinationMode**](ObservabilityPipelineSocketDestinationMode.md) |  | 
**CustomSourceName** | **string** | Custom source name for the logs in Security Lake. | 
**Compression** | Pointer to [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression.md) |  | [optional] 

## Methods

### NewObservabilityPipelineConfigDestinationItem

`func NewObservabilityPipelineConfigDestinationItem(id string, inputs []string, type_ ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType, auth ObservabilityPipelineAwsAuth, bucket string, region string, storageClass ObservabilityPipelineGoogleCloudStorageDestinationStorageClass, acl ObservabilityPipelineGoogleCloudStorageDestinationAcl, encoding ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding, containerName string, clientId string, dcrImmutableId string, table string, tenantId string, customerId string, framing ObservabilityPipelineSocketDestinationFraming, mode ObservabilityPipelineSocketDestinationMode, customSourceName string, ) *ObservabilityPipelineConfigDestinationItem`

NewObservabilityPipelineConfigDestinationItem instantiates a new ObservabilityPipelineConfigDestinationItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineConfigDestinationItemWithDefaults

`func NewObservabilityPipelineConfigDestinationItemWithDefaults() *ObservabilityPipelineConfigDestinationItem`

NewObservabilityPipelineConfigDestinationItemWithDefaults instantiates a new ObservabilityPipelineConfigDestinationItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineConfigDestinationItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineConfigDestinationItem) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineConfigDestinationItem) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineConfigDestinationItem) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineConfigDestinationItem) GetType() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetTypeOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineConfigDestinationItem) SetType(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType)`

SetType sets Type field to given value.


### GetAuth

`func (o *ObservabilityPipelineConfigDestinationItem) GetAuth() ObservabilityPipelineAwsAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetAuthOk() (*ObservabilityPipelineAwsAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineConfigDestinationItem) SetAuth(v ObservabilityPipelineAwsAuth)`

SetAuth sets Auth field to given value.


### GetBucket

`func (o *ObservabilityPipelineConfigDestinationItem) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ObservabilityPipelineConfigDestinationItem) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetKeyPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) GetKeyPrefix() string`

GetKeyPrefix returns the KeyPrefix field if non-nil, zero value otherwise.

### GetKeyPrefixOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetKeyPrefixOk() (*string, bool)`

GetKeyPrefixOk returns a tuple with the KeyPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) SetKeyPrefix(v string)`

SetKeyPrefix sets KeyPrefix field to given value.

### HasKeyPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) HasKeyPrefix() bool`

HasKeyPrefix returns a boolean if a field has been set.

### GetRegion

`func (o *ObservabilityPipelineConfigDestinationItem) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineConfigDestinationItem) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetStorageClass

`func (o *ObservabilityPipelineConfigDestinationItem) GetStorageClass() ObservabilityPipelineGoogleCloudStorageDestinationStorageClass`

GetStorageClass returns the StorageClass field if non-nil, zero value otherwise.

### GetStorageClassOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetStorageClassOk() (*ObservabilityPipelineGoogleCloudStorageDestinationStorageClass, bool)`

GetStorageClassOk returns a tuple with the StorageClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageClass

`func (o *ObservabilityPipelineConfigDestinationItem) SetStorageClass(v ObservabilityPipelineGoogleCloudStorageDestinationStorageClass)`

SetStorageClass sets StorageClass field to given value.


### GetTls

`func (o *ObservabilityPipelineConfigDestinationItem) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineConfigDestinationItem) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineConfigDestinationItem) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetAcl

`func (o *ObservabilityPipelineConfigDestinationItem) GetAcl() ObservabilityPipelineGoogleCloudStorageDestinationAcl`

GetAcl returns the Acl field if non-nil, zero value otherwise.

### GetAclOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetAclOk() (*ObservabilityPipelineGoogleCloudStorageDestinationAcl, bool)`

GetAclOk returns a tuple with the Acl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcl

`func (o *ObservabilityPipelineConfigDestinationItem) SetAcl(v ObservabilityPipelineGoogleCloudStorageDestinationAcl)`

SetAcl sets Acl field to given value.


### GetMetadata

`func (o *ObservabilityPipelineConfigDestinationItem) GetMetadata() []ObservabilityPipelineMetadataEntry`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetMetadataOk() (*[]ObservabilityPipelineMetadataEntry, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ObservabilityPipelineConfigDestinationItem) SetMetadata(v []ObservabilityPipelineMetadataEntry)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ObservabilityPipelineConfigDestinationItem) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetAutoExtractTimestamp

`func (o *ObservabilityPipelineConfigDestinationItem) GetAutoExtractTimestamp() bool`

GetAutoExtractTimestamp returns the AutoExtractTimestamp field if non-nil, zero value otherwise.

### GetAutoExtractTimestampOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetAutoExtractTimestampOk() (*bool, bool)`

GetAutoExtractTimestampOk returns a tuple with the AutoExtractTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoExtractTimestamp

`func (o *ObservabilityPipelineConfigDestinationItem) SetAutoExtractTimestamp(v bool)`

SetAutoExtractTimestamp sets AutoExtractTimestamp field to given value.

### HasAutoExtractTimestamp

`func (o *ObservabilityPipelineConfigDestinationItem) HasAutoExtractTimestamp() bool`

HasAutoExtractTimestamp returns a boolean if a field has been set.

### GetEncoding

`func (o *ObservabilityPipelineConfigDestinationItem) GetEncoding() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetEncodingOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineConfigDestinationItem) SetEncoding(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding)`

SetEncoding sets Encoding field to given value.


### GetIndex

`func (o *ObservabilityPipelineConfigDestinationItem) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *ObservabilityPipelineConfigDestinationItem) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *ObservabilityPipelineConfigDestinationItem) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetSourcetype

`func (o *ObservabilityPipelineConfigDestinationItem) GetSourcetype() string`

GetSourcetype returns the Sourcetype field if non-nil, zero value otherwise.

### GetSourcetypeOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetSourcetypeOk() (*string, bool)`

GetSourcetypeOk returns a tuple with the Sourcetype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcetype

`func (o *ObservabilityPipelineConfigDestinationItem) SetSourcetype(v string)`

SetSourcetype sets Sourcetype field to given value.

### HasSourcetype

`func (o *ObservabilityPipelineConfigDestinationItem) HasSourcetype() bool`

HasSourcetype returns a boolean if a field has been set.

### GetHeaderCustomFields

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderCustomFields() []ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem`

GetHeaderCustomFields returns the HeaderCustomFields field if non-nil, zero value otherwise.

### GetHeaderCustomFieldsOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderCustomFieldsOk() (*[]ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem, bool)`

GetHeaderCustomFieldsOk returns a tuple with the HeaderCustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderCustomFields

`func (o *ObservabilityPipelineConfigDestinationItem) SetHeaderCustomFields(v []ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem)`

SetHeaderCustomFields sets HeaderCustomFields field to given value.

### HasHeaderCustomFields

`func (o *ObservabilityPipelineConfigDestinationItem) HasHeaderCustomFields() bool`

HasHeaderCustomFields returns a boolean if a field has been set.

### GetHeaderHostName

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderHostName() string`

GetHeaderHostName returns the HeaderHostName field if non-nil, zero value otherwise.

### GetHeaderHostNameOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderHostNameOk() (*string, bool)`

GetHeaderHostNameOk returns a tuple with the HeaderHostName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHostName

`func (o *ObservabilityPipelineConfigDestinationItem) SetHeaderHostName(v string)`

SetHeaderHostName sets HeaderHostName field to given value.

### HasHeaderHostName

`func (o *ObservabilityPipelineConfigDestinationItem) HasHeaderHostName() bool`

HasHeaderHostName returns a boolean if a field has been set.

### GetHeaderSourceCategory

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderSourceCategory() string`

GetHeaderSourceCategory returns the HeaderSourceCategory field if non-nil, zero value otherwise.

### GetHeaderSourceCategoryOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderSourceCategoryOk() (*string, bool)`

GetHeaderSourceCategoryOk returns a tuple with the HeaderSourceCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderSourceCategory

`func (o *ObservabilityPipelineConfigDestinationItem) SetHeaderSourceCategory(v string)`

SetHeaderSourceCategory sets HeaderSourceCategory field to given value.

### HasHeaderSourceCategory

`func (o *ObservabilityPipelineConfigDestinationItem) HasHeaderSourceCategory() bool`

HasHeaderSourceCategory returns a boolean if a field has been set.

### GetHeaderSourceName

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderSourceName() string`

GetHeaderSourceName returns the HeaderSourceName field if non-nil, zero value otherwise.

### GetHeaderSourceNameOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetHeaderSourceNameOk() (*string, bool)`

GetHeaderSourceNameOk returns a tuple with the HeaderSourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderSourceName

`func (o *ObservabilityPipelineConfigDestinationItem) SetHeaderSourceName(v string)`

SetHeaderSourceName sets HeaderSourceName field to given value.

### HasHeaderSourceName

`func (o *ObservabilityPipelineConfigDestinationItem) HasHeaderSourceName() bool`

HasHeaderSourceName returns a boolean if a field has been set.

### GetApiVersion

`func (o *ObservabilityPipelineConfigDestinationItem) GetApiVersion() ObservabilityPipelineElasticsearchDestinationApiVersion`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetApiVersionOk() (*ObservabilityPipelineElasticsearchDestinationApiVersion, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *ObservabilityPipelineConfigDestinationItem) SetApiVersion(v ObservabilityPipelineElasticsearchDestinationApiVersion)`

SetApiVersion sets ApiVersion field to given value.

### HasApiVersion

`func (o *ObservabilityPipelineConfigDestinationItem) HasApiVersion() bool`

HasApiVersion returns a boolean if a field has been set.

### GetBulkIndex

`func (o *ObservabilityPipelineConfigDestinationItem) GetBulkIndex() string`

GetBulkIndex returns the BulkIndex field if non-nil, zero value otherwise.

### GetBulkIndexOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetBulkIndexOk() (*string, bool)`

GetBulkIndexOk returns a tuple with the BulkIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBulkIndex

`func (o *ObservabilityPipelineConfigDestinationItem) SetBulkIndex(v string)`

SetBulkIndex sets BulkIndex field to given value.

### HasBulkIndex

`func (o *ObservabilityPipelineConfigDestinationItem) HasBulkIndex() bool`

HasBulkIndex returns a boolean if a field has been set.

### GetKeepalive

`func (o *ObservabilityPipelineConfigDestinationItem) GetKeepalive() int64`

GetKeepalive returns the Keepalive field if non-nil, zero value otherwise.

### GetKeepaliveOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetKeepaliveOk() (*int64, bool)`

GetKeepaliveOk returns a tuple with the Keepalive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepalive

`func (o *ObservabilityPipelineConfigDestinationItem) SetKeepalive(v int64)`

SetKeepalive sets Keepalive field to given value.

### HasKeepalive

`func (o *ObservabilityPipelineConfigDestinationItem) HasKeepalive() bool`

HasKeepalive returns a boolean if a field has been set.

### GetBlobPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) GetBlobPrefix() string`

GetBlobPrefix returns the BlobPrefix field if non-nil, zero value otherwise.

### GetBlobPrefixOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetBlobPrefixOk() (*string, bool)`

GetBlobPrefixOk returns a tuple with the BlobPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlobPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) SetBlobPrefix(v string)`

SetBlobPrefix sets BlobPrefix field to given value.

### HasBlobPrefix

`func (o *ObservabilityPipelineConfigDestinationItem) HasBlobPrefix() bool`

HasBlobPrefix returns a boolean if a field has been set.

### GetContainerName

`func (o *ObservabilityPipelineConfigDestinationItem) GetContainerName() string`

GetContainerName returns the ContainerName field if non-nil, zero value otherwise.

### GetContainerNameOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetContainerNameOk() (*string, bool)`

GetContainerNameOk returns a tuple with the ContainerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerName

`func (o *ObservabilityPipelineConfigDestinationItem) SetContainerName(v string)`

SetContainerName sets ContainerName field to given value.


### GetClientId

`func (o *ObservabilityPipelineConfigDestinationItem) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *ObservabilityPipelineConfigDestinationItem) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetDcrImmutableId

`func (o *ObservabilityPipelineConfigDestinationItem) GetDcrImmutableId() string`

GetDcrImmutableId returns the DcrImmutableId field if non-nil, zero value otherwise.

### GetDcrImmutableIdOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetDcrImmutableIdOk() (*string, bool)`

GetDcrImmutableIdOk returns a tuple with the DcrImmutableId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDcrImmutableId

`func (o *ObservabilityPipelineConfigDestinationItem) SetDcrImmutableId(v string)`

SetDcrImmutableId sets DcrImmutableId field to given value.


### GetTable

`func (o *ObservabilityPipelineConfigDestinationItem) GetTable() string`

GetTable returns the Table field if non-nil, zero value otherwise.

### GetTableOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetTableOk() (*string, bool)`

GetTableOk returns a tuple with the Table field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTable

`func (o *ObservabilityPipelineConfigDestinationItem) SetTable(v string)`

SetTable sets Table field to given value.


### GetTenantId

`func (o *ObservabilityPipelineConfigDestinationItem) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *ObservabilityPipelineConfigDestinationItem) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetCustomerId

`func (o *ObservabilityPipelineConfigDestinationItem) GetCustomerId() string`

GetCustomerId returns the CustomerId field if non-nil, zero value otherwise.

### GetCustomerIdOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetCustomerIdOk() (*string, bool)`

GetCustomerIdOk returns a tuple with the CustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerId

`func (o *ObservabilityPipelineConfigDestinationItem) SetCustomerId(v string)`

SetCustomerId sets CustomerId field to given value.


### GetLogType

`func (o *ObservabilityPipelineConfigDestinationItem) GetLogType() string`

GetLogType returns the LogType field if non-nil, zero value otherwise.

### GetLogTypeOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetLogTypeOk() (*string, bool)`

GetLogTypeOk returns a tuple with the LogType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogType

`func (o *ObservabilityPipelineConfigDestinationItem) SetLogType(v string)`

SetLogType sets LogType field to given value.

### HasLogType

`func (o *ObservabilityPipelineConfigDestinationItem) HasLogType() bool`

HasLogType returns a boolean if a field has been set.

### GetFraming

`func (o *ObservabilityPipelineConfigDestinationItem) GetFraming() ObservabilityPipelineSocketDestinationFraming`

GetFraming returns the Framing field if non-nil, zero value otherwise.

### GetFramingOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetFramingOk() (*ObservabilityPipelineSocketDestinationFraming, bool)`

GetFramingOk returns a tuple with the Framing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFraming

`func (o *ObservabilityPipelineConfigDestinationItem) SetFraming(v ObservabilityPipelineSocketDestinationFraming)`

SetFraming sets Framing field to given value.


### GetMode

`func (o *ObservabilityPipelineConfigDestinationItem) GetMode() ObservabilityPipelineSocketDestinationMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetModeOk() (*ObservabilityPipelineSocketDestinationMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineConfigDestinationItem) SetMode(v ObservabilityPipelineSocketDestinationMode)`

SetMode sets Mode field to given value.


### GetCustomSourceName

`func (o *ObservabilityPipelineConfigDestinationItem) GetCustomSourceName() string`

GetCustomSourceName returns the CustomSourceName field if non-nil, zero value otherwise.

### GetCustomSourceNameOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetCustomSourceNameOk() (*string, bool)`

GetCustomSourceNameOk returns a tuple with the CustomSourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomSourceName

`func (o *ObservabilityPipelineConfigDestinationItem) SetCustomSourceName(v string)`

SetCustomSourceName sets CustomSourceName field to given value.


### GetCompression

`func (o *ObservabilityPipelineConfigDestinationItem) GetCompression() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ObservabilityPipelineConfigDestinationItem) GetCompressionOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ObservabilityPipelineConfigDestinationItem) SetCompression(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ObservabilityPipelineConfigDestinationItem) HasCompression() bool`

HasCompression returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


