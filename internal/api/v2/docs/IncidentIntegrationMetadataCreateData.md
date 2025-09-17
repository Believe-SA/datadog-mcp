# IncidentIntegrationMetadataCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentIntegrationMetadataAttributes**](IncidentIntegrationMetadataAttributes.md) |  | 
**Type** | [**IncidentIntegrationMetadataType**](IncidentIntegrationMetadataType.md) |  | [default to INCIDENT_INTEGRATIONS]

## Methods

### NewIncidentIntegrationMetadataCreateData

`func NewIncidentIntegrationMetadataCreateData(attributes IncidentIntegrationMetadataAttributes, type_ IncidentIntegrationMetadataType, ) *IncidentIntegrationMetadataCreateData`

NewIncidentIntegrationMetadataCreateData instantiates a new IncidentIntegrationMetadataCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataCreateDataWithDefaults

`func NewIncidentIntegrationMetadataCreateDataWithDefaults() *IncidentIntegrationMetadataCreateData`

NewIncidentIntegrationMetadataCreateDataWithDefaults instantiates a new IncidentIntegrationMetadataCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentIntegrationMetadataCreateData) GetAttributes() IncidentIntegrationMetadataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentIntegrationMetadataCreateData) GetAttributesOk() (*IncidentIntegrationMetadataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentIntegrationMetadataCreateData) SetAttributes(v IncidentIntegrationMetadataAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *IncidentIntegrationMetadataCreateData) GetType() IncidentIntegrationMetadataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentIntegrationMetadataCreateData) GetTypeOk() (*IncidentIntegrationMetadataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentIntegrationMetadataCreateData) SetType(v IncidentIntegrationMetadataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


