export const seedance = [
  ['2.0', '4–15', '480p / 720p / 1080p / 4K', '28', '46'],
  ['2.0 Fast', '4–15', '480p / 720p', '22', '37'],
  ['2.0 Mini', '4–15', '480p / 720p', '14', '23'],
  ['2.5', '4–30', '480p / 720p / 1080p / 4K', '42', '70'],
  ['2.5 Flash', '4–30', '480p / 720p', '28', '46'],
  ['2.6', '4–30', '720p / 1080p / 4K', '42', '70'],
].map(([name, time, sizes, video, other]) => ({
  name,
  time,
  sizes,
  video,
  other,
  id: 'doubao-seedance-' + name.toLowerCase().replace(' ', '-'),
}))
