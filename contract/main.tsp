import "@typespec/http";
import "@typespec/openapi3";
import "@typespec/versioning";

using TypeSpec.Http;
using Versioning;

@versioned(Versions)
@service(#{
  title: "Calendar Booking API",
})
@server("http://localhost:8080", "Local development")
@doc("""
API сервиса бронирования встреч.

Роли:
- владелец календаря (один заранее заданный профиль, без авторизации) создаёт типы встреч и смотрит предстоящие брони;
- гость без регистрации выбирает тип встречи, смотрит свободные слоты в окне 14 дней и создаёт бронирование.

Политика записи:
- часовой пояс владельца: Europe/Moscow;
- рабочие часы: ежедневно 09:00–18:00;
- окно записи: 14 календарных дней с завтрашнего дня по времени владельца (завтра — день 1, сегодня+14 — день 14 включительно);
- длительность слота равна durationMinutes типа встречи; шаг стартов тоже равен durationMinutes; старты выровнены по 09:00;
- интервалы полуоткрытые [start, end): стык разрешён, пересечение запрещено для любых типов встреч;
- durationMinutes: целое от 15 до 540, кратно 15.
""")
namespace CalendarBooking;

enum Versions {
  v1: "1.0.0",
}

@doc("Код ошибки для обработки на клиенте.")
enum ErrorCode {
  @doc("Некорректный запрос или поля не прошли валидацию.")
  validation_error,

  @doc("Тип встречи не найден.")
  event_type_not_found,

  @doc("Выбранное время уже занято или пересекается с существующей бронью.")
  slot_conflict,

  @doc("Слот вне окна записи, рабочих часов или не совпадает с кандидатным стартом.")
  slot_unavailable,

  @doc("Внутренняя ошибка сервера.")
  internal_error,
}

@doc("Ошибка в формате RFC 9457 application/problem+json.")
model ProblemDetails {
  @doc("URI типа ошибки.")
  type: string;

  @doc("Краткое человекочитаемое название.")
  title: string;

  @doc("HTTP-статус.")
  status: int32;

  @doc("Подробное описание для пользователя.")
  detail: string;

  @doc("Машиночитаемый код ошибки.")
  code: ErrorCode;

  @doc("URI запроса, если применимо.")
  instance?: string;
}

@error
model ProblemValidation {
  @statusCode statusCode: 400;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@error
model ProblemNotFound {
  @statusCode statusCode: 404;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@error
model ProblemConflict {
  @statusCode statusCode: 409;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@error
model ProblemUnprocessable {
  @statusCode statusCode: 422;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@error
model ProblemServiceUnavailable {
  @statusCode statusCode: 503;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@error
model ProblemInternal {
  @statusCode statusCode: 500;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

@doc("Ответ проверки работоспособности.")
model HealthResponse {
  @doc("Статус приложения и БД: ok.")
  status: string;
}

@doc("Тип встречи, создаваемый владельцем календаря.")
model EventType {
  @doc("UUID, сгенерированный сервером.")
  @format("uuid")
  id: string;

  @doc("Название типа встречи.")
  @minLength(1)
  @maxLength(1000)
  title: string;

  @doc("Описание типа встречи.")
  @minLength(1)
  @maxLength(1000)
  description: string;

  @doc("Длительность встречи в минутах: 15…540, кратно 15.")
  @minValue(15)
  @maxValue(540)
  durationMinutes: int32;
}

@doc("Запрос на создание типа встречи. id генерирует сервер.")
model CreateEventTypeRequest {
  @doc("Название типа встречи.")
  @minLength(1)
  @maxLength(1000)
  title: string;

  @doc("Описание типа встречи.")
  @minLength(1)
  @maxLength(1000)
  description: string;

  @doc("Длительность встречи в минутах: 15…540, кратно 15.")
  @minValue(15)
  @maxValue(540)
  durationMinutes: int32;
}

model EventTypeCreated {
  @statusCode statusCode: 201;
  @body body: EventType;
}

@doc("Кандидатный слот записи.")
model Slot {
  @doc("Начало слота (RFC 3339 с явным смещением).")
  start: utcDateTime;

  @doc("Окончание слота: start + durationMinutes.")
  end: utcDateTime;

  @doc("Свободен ли слот для записи.")
  available: boolean;
}

@doc("День календарного окна записи.")
model AvailabilityDay {
  @doc("Дата дня по времени владельца в формате YYYY-MM-DD.")
  @pattern("^\\d{4}-\\d{2}-\\d{2}$")
  date: string;

  @doc("Кандидатные слоты дня.")
  slots: Slot[];
}

@doc("Доступность выбранного типа встречи на 14 дней вперёд.")
model Availability {
  @doc("Тип встречи.")
  eventType: EventType;

  @doc("Часовой пояс владельца: Europe/Moscow.")
  timeZone: string;

  @doc("Первый день окна (завтра), YYYY-MM-DD.")
  windowStart: string;

  @doc("Последний день окна включительно, YYYY-MM-DD.")
  windowEnd: string;

  @doc("14 дней окна по порядку.")
  days: AvailabilityDay[];
}

@doc("Запрос на создание брони. end вычисляет сервер.")
model CreateBookingRequest {
  @doc("Идентификатор типа встречи.")
  @format("uuid")
  eventTypeId: string;

  @doc("Начало встречи (RFC 3339 с явным смещением); должно совпадать с кандидатным стартом в текущем окне.")
  start: utcDateTime;

  @doc("Имя гостя.")
  @minLength(1)
  @maxLength(100)
  guestName: string;

  @doc("Контакт гостя: email или телефон.")
  @minLength(1)
  @maxLength(200)
  guestContact: string;
}

@doc("Созданное бронирование.")
model Booking {
  @doc("UUID брони.")
  @format("uuid")
  id: string;

  @doc("Идентификатор типа встречи.")
  @format("uuid")
  eventTypeId: string;

  @doc("Начало встречи.")
  start: utcDateTime;

  @doc("Окончание встречи.")
  end: utcDateTime;

  @doc("Имя гостя.")
  guestName: string;

  @doc("Контакт гостя.")
  guestContact: string;

  @doc("Время создания брони.")
  createdAt: utcDateTime;
}

model BookingCreated {
  @statusCode statusCode: 201;
  @body body: Booking;
}

@doc("Предстоящая встреча в списке владельца.")
model UpcomingBooking {
  @doc("UUID брони.")
  @format("uuid")
  id: string;

  @doc("Тип встречи.")
  eventType: EventType;

  @doc("Начало встречи.")
  start: utcDateTime;

  @doc("Окончание встречи.")
  end: utcDateTime;

  @doc("Имя гостя.")
  guestName: string;

  @doc("Контакт гостя.")
  guestContact: string;

  @doc("Время создания брони.")
  createdAt: utcDateTime;
}

@tag("Health")
@route("/api/health")
interface Health {
  @doc("Проверка приложения и доступности БД.")
  @get
  getHealth(): HealthResponse | ProblemServiceUnavailable | ProblemInternal;
}

@tag("EventTypes")
@route("/api/event-types")
interface EventTypes {
  @doc("Список всех типов встреч.")
  @get
  listEventTypes(): EventType[] | ProblemInternal;

  @doc("Создание типа встречи владельцем. id (UUID) генерирует сервер.")
  @post
  createEventType(@body body: CreateEventTypeRequest):
    | EventTypeCreated
    | ProblemValidation
    | ProblemInternal;

  @doc("Доступность выбранного типа встречи на 14 дней текущего окна.")
  @route("/{eventTypeId}/availability")
  @get
  getAvailability(@path @format("uuid") eventTypeId: string):
    | Availability
    | ProblemNotFound
    | ProblemInternal;
}

@tag("Bookings")
@route("/api/bookings")
interface Bookings {
  @doc("Предстоящие встречи всех типов для владельца: start >= now, сортировка по возрастанию старта.")
  @get
  listUpcomingBookings(): UpcomingBooking[] | ProblemInternal;

  @doc("Создание брони гостем. Пересечение интервалов запрещено, включая разные типы встреч.")
  @post
  createBooking(@body body: CreateBookingRequest):
    | BookingCreated
    | ProblemValidation
    | ProblemNotFound
    | ProblemConflict
    | ProblemUnprocessable
    | ProblemInternal;
}
