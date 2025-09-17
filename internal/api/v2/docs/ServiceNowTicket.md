# ServiceNowTicket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Result** | Pointer to [**ServiceNowTicketResult**](ServiceNowTicketResult.md) |  | [optional] 
**Status** | Pointer to [**Case3rdPartyTicketStatus**](Case3rdPartyTicketStatus.md) |  | [optional] [default to IN_PROGRESS]

## Methods

### NewServiceNowTicket

`func NewServiceNowTicket() *ServiceNowTicket`

NewServiceNowTicket instantiates a new ServiceNowTicket object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceNowTicketWithDefaults

`func NewServiceNowTicketWithDefaults() *ServiceNowTicket`

NewServiceNowTicketWithDefaults instantiates a new ServiceNowTicket object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResult

`func (o *ServiceNowTicket) GetResult() ServiceNowTicketResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ServiceNowTicket) GetResultOk() (*ServiceNowTicketResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ServiceNowTicket) SetResult(v ServiceNowTicketResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *ServiceNowTicket) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetStatus

`func (o *ServiceNowTicket) GetStatus() Case3rdPartyTicketStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ServiceNowTicket) GetStatusOk() (*Case3rdPartyTicketStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ServiceNowTicket) SetStatus(v Case3rdPartyTicketStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ServiceNowTicket) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


