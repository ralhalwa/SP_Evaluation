const calendar = new Intl.DateTimeFormat('sv-SE',{timeZone:'Asia/Bahrain',year:'numeric',month:'2-digit',day:'2-digit'})
export const todayInBahrain = () => calendar.format(new Date())
export function statusFor(endAt,today){
  if (!endAt || !Number.isFinite(Date.parse(endAt))) return 'Unknown'
  return calendar.format(new Date(endAt)) < today ? 'Inactive' : 'Active'
}
