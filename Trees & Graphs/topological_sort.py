
from collections import deque


def can_finish_courses(num_courses: int, prerequisites: list[list[int]]):
    adj = [[] for _ in range(num_courses)]
    degrees = [0]*num_courses
    
    for course, prerequisit in prerequisites:                
        adj[prerequisit].append(course)
        degrees[course] += 1

    queue = deque([i for i in range(num_courses) if degrees[i]==0])    
    passed_courses = 0
    while queue:
        course = queue.popleft()
        passed_courses += 1

        for next_course in adj[course]:            
            degrees[next_course] -= 1            
            if degrees[next_course] == 0:
                queue.append(next_course)

    return passed_courses == num_courses


print(can_finish_courses(5, [[1, 0], [2, 0], [3, 1], [3, 2], [2, 3]])) # False
print(can_finish_courses(5, [[1, 0], [2, 0], [3, 1], [3, 2]])) # True
