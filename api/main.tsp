import "@typespec/http";
import "@typespec/openapi";
import "./models.tsp";

using Http;
using OpenAPI;

@service(#{ title: "Booking Calendar API" })
@info(#{ version: "1.0.0" })
namespace BookingCalendar;

@route("/healthz")
@get
@operationId("healthz")
op health(): Health;

@route("/api/v1/organizer")
@get
@operationId("getOrganizerProfile")
op getOrganizerProfile(): OrganizerProfile;

@route("/api/v1/meeting-types")
@get
@operationId("listMeetingTypes")
op listMeetingTypes(): MeetingTypeList | ApiError;

@route("/api/v1/meeting-types")
@post
@operationId("createMeetingType")
op createMeetingType(@body body: CreateMeetingTypeRequest): {
  @statusCode statusCode: 201;
  @body body: MeetingType;
} | ApiError;

@route("/api/v1/meeting-types/{meetingTypeId}/slots")
@get
@operationId("listAvailableSlots")
op listAvailableSlots(
  @path
  @format("uuid")
  meetingTypeId: string,
  @query
  @pattern("^\\d{4}-\\d{2}-\\d{2}$")
  from?: string,
  @query
  @pattern("^\\d{4}-\\d{2}-\\d{2}$")
  to?: string,
): SlotList | ApiError;

@route("/api/v1/bookings")
@get
@operationId("listBookings")
op listBookings(
  @query
  upcoming?: boolean,
): BookingList | ApiError;

@route("/api/v1/bookings")
@post
@operationId("createBooking")
op createBooking(@body body: CreateBookingRequest): {
  @statusCode statusCode: 201;
  @body body: Booking;
} | ApiError;
