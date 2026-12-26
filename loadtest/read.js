// Anonymous browsing, the traffic a forum mostly gets.
import { arrivals, browse, discover, RATE, thresholds } from './lib.js'

export const options = { scenarios: { readers: arrivals(RATE) }, thresholds }
export const setup = discover
export default browse
