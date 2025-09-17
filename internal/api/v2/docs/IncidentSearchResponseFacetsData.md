# IncidentSearchResponseFacetsData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Commander** | Pointer to [**[]IncidentSearchResponseUserFacetData**](IncidentSearchResponseUserFacetData.md) | Facet data for incident commander users. | [optional] 
**CreatedBy** | Pointer to [**[]IncidentSearchResponseUserFacetData**](IncidentSearchResponseUserFacetData.md) | Facet data for incident creator users. | [optional] 
**Fields** | Pointer to [**[]IncidentSearchResponsePropertyFieldFacetData**](IncidentSearchResponsePropertyFieldFacetData.md) | Facet data for incident property fields. | [optional] 
**Impact** | Pointer to [**[]IncidentSearchResponseFieldFacetData**](IncidentSearchResponseFieldFacetData.md) | Facet data for incident impact attributes. | [optional] 
**LastModifiedBy** | Pointer to [**[]IncidentSearchResponseUserFacetData**](IncidentSearchResponseUserFacetData.md) | Facet data for incident last modified by users. | [optional] 
**Postmortem** | Pointer to [**[]IncidentSearchResponseFieldFacetData**](IncidentSearchResponseFieldFacetData.md) | Facet data for incident postmortem existence. | [optional] 
**Responder** | Pointer to [**[]IncidentSearchResponseUserFacetData**](IncidentSearchResponseUserFacetData.md) | Facet data for incident responder users. | [optional] 
**Severity** | Pointer to [**[]IncidentSearchResponseFieldFacetData**](IncidentSearchResponseFieldFacetData.md) | Facet data for incident severity attributes. | [optional] 
**State** | Pointer to [**[]IncidentSearchResponseFieldFacetData**](IncidentSearchResponseFieldFacetData.md) | Facet data for incident state attributes. | [optional] 
**TimeToRepair** | Pointer to [**[]IncidentSearchResponseNumericFacetData**](IncidentSearchResponseNumericFacetData.md) | Facet data for incident time to repair metrics. | [optional] 
**TimeToResolve** | Pointer to [**[]IncidentSearchResponseNumericFacetData**](IncidentSearchResponseNumericFacetData.md) | Facet data for incident time to resolve metrics. | [optional] 

## Methods

### NewIncidentSearchResponseFacetsData

`func NewIncidentSearchResponseFacetsData() *IncidentSearchResponseFacetsData`

NewIncidentSearchResponseFacetsData instantiates a new IncidentSearchResponseFacetsData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentSearchResponseFacetsDataWithDefaults

`func NewIncidentSearchResponseFacetsDataWithDefaults() *IncidentSearchResponseFacetsData`

NewIncidentSearchResponseFacetsDataWithDefaults instantiates a new IncidentSearchResponseFacetsData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommander

`func (o *IncidentSearchResponseFacetsData) GetCommander() []IncidentSearchResponseUserFacetData`

GetCommander returns the Commander field if non-nil, zero value otherwise.

### GetCommanderOk

`func (o *IncidentSearchResponseFacetsData) GetCommanderOk() (*[]IncidentSearchResponseUserFacetData, bool)`

GetCommanderOk returns a tuple with the Commander field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommander

`func (o *IncidentSearchResponseFacetsData) SetCommander(v []IncidentSearchResponseUserFacetData)`

SetCommander sets Commander field to given value.

### HasCommander

`func (o *IncidentSearchResponseFacetsData) HasCommander() bool`

HasCommander returns a boolean if a field has been set.

### GetCreatedBy

`func (o *IncidentSearchResponseFacetsData) GetCreatedBy() []IncidentSearchResponseUserFacetData`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *IncidentSearchResponseFacetsData) GetCreatedByOk() (*[]IncidentSearchResponseUserFacetData, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *IncidentSearchResponseFacetsData) SetCreatedBy(v []IncidentSearchResponseUserFacetData)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *IncidentSearchResponseFacetsData) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetFields

`func (o *IncidentSearchResponseFacetsData) GetFields() []IncidentSearchResponsePropertyFieldFacetData`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *IncidentSearchResponseFacetsData) GetFieldsOk() (*[]IncidentSearchResponsePropertyFieldFacetData, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *IncidentSearchResponseFacetsData) SetFields(v []IncidentSearchResponsePropertyFieldFacetData)`

SetFields sets Fields field to given value.

### HasFields

`func (o *IncidentSearchResponseFacetsData) HasFields() bool`

HasFields returns a boolean if a field has been set.

### GetImpact

`func (o *IncidentSearchResponseFacetsData) GetImpact() []IncidentSearchResponseFieldFacetData`

GetImpact returns the Impact field if non-nil, zero value otherwise.

### GetImpactOk

`func (o *IncidentSearchResponseFacetsData) GetImpactOk() (*[]IncidentSearchResponseFieldFacetData, bool)`

GetImpactOk returns a tuple with the Impact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpact

`func (o *IncidentSearchResponseFacetsData) SetImpact(v []IncidentSearchResponseFieldFacetData)`

SetImpact sets Impact field to given value.

### HasImpact

`func (o *IncidentSearchResponseFacetsData) HasImpact() bool`

HasImpact returns a boolean if a field has been set.

### GetLastModifiedBy

`func (o *IncidentSearchResponseFacetsData) GetLastModifiedBy() []IncidentSearchResponseUserFacetData`

GetLastModifiedBy returns the LastModifiedBy field if non-nil, zero value otherwise.

### GetLastModifiedByOk

`func (o *IncidentSearchResponseFacetsData) GetLastModifiedByOk() (*[]IncidentSearchResponseUserFacetData, bool)`

GetLastModifiedByOk returns a tuple with the LastModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedBy

`func (o *IncidentSearchResponseFacetsData) SetLastModifiedBy(v []IncidentSearchResponseUserFacetData)`

SetLastModifiedBy sets LastModifiedBy field to given value.

### HasLastModifiedBy

`func (o *IncidentSearchResponseFacetsData) HasLastModifiedBy() bool`

HasLastModifiedBy returns a boolean if a field has been set.

### GetPostmortem

`func (o *IncidentSearchResponseFacetsData) GetPostmortem() []IncidentSearchResponseFieldFacetData`

GetPostmortem returns the Postmortem field if non-nil, zero value otherwise.

### GetPostmortemOk

`func (o *IncidentSearchResponseFacetsData) GetPostmortemOk() (*[]IncidentSearchResponseFieldFacetData, bool)`

GetPostmortemOk returns a tuple with the Postmortem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostmortem

`func (o *IncidentSearchResponseFacetsData) SetPostmortem(v []IncidentSearchResponseFieldFacetData)`

SetPostmortem sets Postmortem field to given value.

### HasPostmortem

`func (o *IncidentSearchResponseFacetsData) HasPostmortem() bool`

HasPostmortem returns a boolean if a field has been set.

### GetResponder

`func (o *IncidentSearchResponseFacetsData) GetResponder() []IncidentSearchResponseUserFacetData`

GetResponder returns the Responder field if non-nil, zero value otherwise.

### GetResponderOk

`func (o *IncidentSearchResponseFacetsData) GetResponderOk() (*[]IncidentSearchResponseUserFacetData, bool)`

GetResponderOk returns a tuple with the Responder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponder

`func (o *IncidentSearchResponseFacetsData) SetResponder(v []IncidentSearchResponseUserFacetData)`

SetResponder sets Responder field to given value.

### HasResponder

`func (o *IncidentSearchResponseFacetsData) HasResponder() bool`

HasResponder returns a boolean if a field has been set.

### GetSeverity

`func (o *IncidentSearchResponseFacetsData) GetSeverity() []IncidentSearchResponseFieldFacetData`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *IncidentSearchResponseFacetsData) GetSeverityOk() (*[]IncidentSearchResponseFieldFacetData, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *IncidentSearchResponseFacetsData) SetSeverity(v []IncidentSearchResponseFieldFacetData)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *IncidentSearchResponseFacetsData) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetState

`func (o *IncidentSearchResponseFacetsData) GetState() []IncidentSearchResponseFieldFacetData`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *IncidentSearchResponseFacetsData) GetStateOk() (*[]IncidentSearchResponseFieldFacetData, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *IncidentSearchResponseFacetsData) SetState(v []IncidentSearchResponseFieldFacetData)`

SetState sets State field to given value.

### HasState

`func (o *IncidentSearchResponseFacetsData) HasState() bool`

HasState returns a boolean if a field has been set.

### GetTimeToRepair

`func (o *IncidentSearchResponseFacetsData) GetTimeToRepair() []IncidentSearchResponseNumericFacetData`

GetTimeToRepair returns the TimeToRepair field if non-nil, zero value otherwise.

### GetTimeToRepairOk

`func (o *IncidentSearchResponseFacetsData) GetTimeToRepairOk() (*[]IncidentSearchResponseNumericFacetData, bool)`

GetTimeToRepairOk returns a tuple with the TimeToRepair field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeToRepair

`func (o *IncidentSearchResponseFacetsData) SetTimeToRepair(v []IncidentSearchResponseNumericFacetData)`

SetTimeToRepair sets TimeToRepair field to given value.

### HasTimeToRepair

`func (o *IncidentSearchResponseFacetsData) HasTimeToRepair() bool`

HasTimeToRepair returns a boolean if a field has been set.

### GetTimeToResolve

`func (o *IncidentSearchResponseFacetsData) GetTimeToResolve() []IncidentSearchResponseNumericFacetData`

GetTimeToResolve returns the TimeToResolve field if non-nil, zero value otherwise.

### GetTimeToResolveOk

`func (o *IncidentSearchResponseFacetsData) GetTimeToResolveOk() (*[]IncidentSearchResponseNumericFacetData, bool)`

GetTimeToResolveOk returns a tuple with the TimeToResolve field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeToResolve

`func (o *IncidentSearchResponseFacetsData) SetTimeToResolve(v []IncidentSearchResponseNumericFacetData)`

SetTimeToResolve sets TimeToResolve field to given value.

### HasTimeToResolve

`func (o *IncidentSearchResponseFacetsData) HasTimeToResolve() bool`

HasTimeToResolve returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


