# SecurityMonitoringThirdPartyRootQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**Query** | Pointer to **string** | Query to run on logs. | [optional] 

## Methods

### NewSecurityMonitoringThirdPartyRootQuery

`func NewSecurityMonitoringThirdPartyRootQuery() *SecurityMonitoringThirdPartyRootQuery`

NewSecurityMonitoringThirdPartyRootQuery instantiates a new SecurityMonitoringThirdPartyRootQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringThirdPartyRootQueryWithDefaults

`func NewSecurityMonitoringThirdPartyRootQueryWithDefaults() *SecurityMonitoringThirdPartyRootQuery`

NewSecurityMonitoringThirdPartyRootQueryWithDefaults instantiates a new SecurityMonitoringThirdPartyRootQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupByFields

`func (o *SecurityMonitoringThirdPartyRootQuery) GetGroupByFields() []string`

GetGroupByFields returns the GroupByFields field if non-nil, zero value otherwise.

### GetGroupByFieldsOk

`func (o *SecurityMonitoringThirdPartyRootQuery) GetGroupByFieldsOk() (*[]string, bool)`

GetGroupByFieldsOk returns a tuple with the GroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupByFields

`func (o *SecurityMonitoringThirdPartyRootQuery) SetGroupByFields(v []string)`

SetGroupByFields sets GroupByFields field to given value.

### HasGroupByFields

`func (o *SecurityMonitoringThirdPartyRootQuery) HasGroupByFields() bool`

HasGroupByFields returns a boolean if a field has been set.

### GetQuery

`func (o *SecurityMonitoringThirdPartyRootQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SecurityMonitoringThirdPartyRootQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SecurityMonitoringThirdPartyRootQuery) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SecurityMonitoringThirdPartyRootQuery) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


