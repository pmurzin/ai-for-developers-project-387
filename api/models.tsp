namespace BookingCalendar;

model Health {
  status: "ok";
}

enum ErrorCode {
  VALIDATION_ERROR,
  SLOT_OUT_OF_WINDOW,
  MEETING_TYPE_NOT_FOUND,
  SLOT_TAKEN,
  NOT_FOUND,
  INTERNAL_ERROR,
}

@error
model ApiError {
  code: ErrorCode;
  message: string;
}

model OrganizerProfile {
  timezone: string;
  workingDays: int32[];
  workStart: string;
  workEnd: string;
  slotStepMinutes: int32;
  windowDays: int32;
  minDurationMinutes: int32;
  maxDurationMinutes: int32;
  durationStepMinutes: int32;
}

model MeetingType {
  @format("uuid")
  id: string;
  title: string;
  description: string;
  durationMinutes: int32;
  createdAt: utcDateTime;
}

model CreateMeetingTypeRequest {
  @minLength(1)
  @maxLength(100)
  title: string;
  @minLength(1)
  @maxLength(500)
  description: string;
  @minValue(15)
  @maxValue(240)
  durationMinutes: int32;
}

model MeetingTypeList {
  items: MeetingType[];
}

model Slot {
  start: utcDateTime;
  end: utcDateTime;
}

model SlotList {
  items: Slot[];
}

model Booking {
  @format("uuid")
  id: string;
  @format("uuid")
  meetingTypeId: string;
  meetingTypeTitle: string;
  start: utcDateTime;
  end: utcDateTime;
  guestName: string;
  guestEmail: string;
  @maxLength(500)
  guestNote?: string;
  createdAt: utcDateTime;
}

model CreateBookingRequest {
  @format("uuid")
  meetingTypeId: string;
  start: utcDateTime;
  guestName: string;
  guestEmail: string;
  @maxLength(500)
  guestNote?: string;
}

model BookingList {
  items: Booking[];
}
