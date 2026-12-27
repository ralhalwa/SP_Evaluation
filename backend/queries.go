package main

const events = `query GetPiscines($offset:Int!) {
  event(
    limit: 100 offset: $offset
    where: {
      object: { name: { _eq: "Piscine Go" } }
    }
    order_by: [{ startAt: desc }, { id:desc }]
  ) {
    id
    startAt
    endAt
  }
}`
const people = `query GetPiscineParticipants($Piscine: Int!, $offset:Int!) {
  event_user(order_by:{userLogin:asc}
    limit: 100 offset: $offset
    where: {
      event: { id: { _eq: $Piscine } }
      user: {
        _not: {
          records: {
            _and: [
              { typeName: { _in: ["blocked-long", "expelled"] } }
              { endAt: { _is_null: true } }
            ]
          }
        }
      }
    }
  ) {
    level

    user {
      id
      picture: attrs(path: "pro-picUploadId")
      firstName
      lastName
      login
      dateOfBirth: attrs(path: "dateOfBirth")
      qualification: attrs(path: "qualification")
      university: attrs(path: "schoolanddegree")
      degree: attrs(path: "Degree")

      xp: transactions_aggregate(where: {type: {_eq: "xp"}, event: {id: {_eq: $Piscine}}}) {
        aggregate { sum { amount } }
      }
      LastEx: transactions(
        limit: 1
        order_by: { createdAt: desc }
        where: {
          event: { id: { _eq: $Piscine } }
        }
      ) {
        path
      }

      LastSubmit: transactions(
        limit: 1
        order_by: { createdAt: desc }
        where: {
          event: { id: { _eq: $Piscine } }
        }
      ) {
        createdAt
      }

      CP1: progresses_aggregate(
        distinct_on: path
        where: {
          _and: [
            {
              path: {
                _regex: "bahrain/bh-piscine/checkpoint-01(/|$)"
              }
            }
            { grade: { _eq: 1 } }
            {
              event: {
                parent: { id: { _eq: $Piscine } }
              }
            }
          ]
        }
      ) {
        aggregate {
          count
        }
      }

      CP2: progresses_aggregate(
        distinct_on: path
        where: {
          _and: [
            {
              path: {
                _regex: "bahrain/bh-piscine/checkpoint-02(/|$)"
              }
            }
            { grade: { _eq: 1 } }
            {
              event: {
                parent: { id: { _eq: $Piscine } }
              }
            }
          ]
        }
      ) {
        aggregate {
          count
        }
      }

      CP3: progresses_aggregate(
        distinct_on: path
        where: {
          _and: [
            {
              path: {
                _regex: "bahrain/bh-piscine/checkpoint-03(/|$)"
              }
            }
            { grade: { _eq: 1 } }
            {
              event: {
                parent: { id: { _eq: $Piscine } }
              }
            }
          ]
        }
      ) {
        aggregate {
          count
        }
      }
    }
  }
}`
const modules = `query GetSelectedStudents($offset:Int!) {
  event_user(order_by:{userLogin:asc}
    limit: 100 offset: $offset
    where: {
      event: {
        object: { name: { _eq: "Module" } }
      }
    }
  ) {
    userLogin
  }
}`
