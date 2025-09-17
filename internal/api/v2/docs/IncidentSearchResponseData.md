# IncidentSearchResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentSearchResponseAttributes**](IncidentSearchResponseAttributes.md) |  | [optional] 
**Type** | Pointer to [**IncidentSearchResultsType**](IncidentSearchResultsType.md) |  | [optional] [default to INCIDENTS_SEARCH_RESULTS]

## Methods

### NewIncidentSearchResponseData

`func NewIncidentSearchResponseData() *IncidentSearchResponseData`

NewIncidentSearchResponseData instantiates a new IncidentSearchResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentSearchResponseDataWithDefaults

`func NewIncidentSearchResponseDataWithDefaults() *IncidentSearchResponseData`

NewIncidentSearchResponseDataWithDefaults instantiates a new IncidentSearchResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentSearchResponseData) GetAttributes() IncidentSearchResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentSearchResponseData) GetAttributesOk() (*IncidentSearchResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentSearchResponseData) SetAttributes(v IncidentSearchResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentSearchResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *IncidentSearchResponseData) GetType() IncidentSearchResultsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentSearchResponseData) GetTypeOk() (*IncidentSearchResultsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentSearchResponseData) SetType(v IncidentSearchResultsType)`

SetType sets Type field to given value.

### HasType

`func (o *IncidentSearchResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


