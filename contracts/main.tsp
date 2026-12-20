import "@typespec/http";

using TypeSpec.Http;

// Контракт API «Календаря звонков»: типы встреч и запись на звонок.
// Инфраструктура контракта — тикет #20; полный контракт пяти эндпоинтов — тикет #21.

@service(#{title: "Календарь звонков API"})
namespace CallCalendar;

model MeetingType {
  id: string;
  title: string;
  description: string;
  durationMinutes: int32;
}

@route("/api/meeting-types")
interface MeetingTypes {
  @get list(): MeetingType[];
}